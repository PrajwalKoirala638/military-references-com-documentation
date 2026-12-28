// Command main downloads every PDF linked from the military-references.com category pages.
package main // Declare the executable package.

import ( // Import standard library packages only.
	"bufio"         // Peek at the first bytes of a download.
	"context"       // Cancel requests when the user presses Ctrl+C.
	"crypto/sha256" // Build short unique suffixes for file names.
	"crypto/tls"    // Configure certificate checking.
	"errors"        // Inspect wrapped errors.
	"fmt"           // Format strings and errors.
	"html"          // Decode HTML entities inside links.
	"io"            // Copy response bodies to disk.
	"io/fs"         // Recognise the "file does not exist" error.
	"log/slog"      // Write structured, levelled logs.
	"net/http"      // Send HTTP requests.
	"net/url"       // Parse and resolve links.
	"os"            // Work with files and folders.
	"os/signal"     // Listen for interrupt signals.
	"path"          // Split URL paths.
	"path/filepath" // Build local file paths.
	"regexp"        // Find links in the HTML.
	"strings"       // Manipulate text.
	"time"          // Set timeouts and delays.
	"unicode/utf8"  // Shorten names without splitting characters.
) // End of imports.

const ( // Fixed settings.
	downloadDirectory       = "PDFs"                                                                                                           // Folder that receives the files.
	userAgent               = "Mozilla/5.0 (X11; CrOS x86_64 14541.0.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/150.0.0.0 Safari/537.36" // Browser identity sent to the server.
	maximumAttempts         = 3                                                                                                                // Attempts per request before giving up.
	maximumFileNameBytes    = 200                                                                                                              // Stay under the usual 255-byte file name limit.
	maximumStalledAttempts  = 5                                                                                                                // Consecutive transfers without new data before giving up.
	maximumTransferAttempts = 500                                                                                                              // Hard limit on resume requests for one file.
	delayBetweenAttempts    = 5 * time.Second                                                                                                  // Base wait before retrying.
	delayBetweenDownloads   = 1 * time.Second                                                                                                  // Pause after each download.
	maximumRequestDuration  = 30 * time.Minute                                                                                                 // Upper limit for one large file.
) // End of constants.

var categoryPageAddresses = []string{ // Pages to scrape.
	"https://www.military-references.com/books/tanks-technical-manuals/",           // Tanks.
	"https://www.military-references.com/books/ifv-bmp-technical-manuals/",         // Infantry fighting vehicles.
	"https://www.military-references.com/books/spg-gmc-technical-manuals/",         // Self-propelled guns.
	"https://www.military-references.com/books/mlrs-technical-manuals/",            // Rocket launchers.
	"https://www.military-references.com/books/armored-wheeled-vehicles-manuals/",  // Wheeled armour.
	"https://www.military-references.com/books/military-tracked-vehicles-manuals/", // Tracked vehicles.
	"https://www.military-references.com/books/anti-aircraft-warfare-manuals/",     // Anti-aircraft systems.
	"https://www.military-references.com/books/machine-guns-manuals/",              // Machine guns.
} // End of page list.

var hyperlinkPattern = regexp.MustCompile(`(?i)\bhref\s*=\s*(?:"([^"]*)"|'([^']*)')`) // Match quoted href values.

type documentLink struct { // One PDF to download.
	address       string // Full URL of the PDF.
	fileName      string // Name used on disk.
	oldFileName   string // Original name, used by the first versions.
	plainFileName string // Cleaned name without a code, used by the previous version.
} // End of documentLink.

type pageFetcher interface { // Anything that can request a URL.
	fetch(requestContext context.Context, address string, startByte int64) (*http.Response, error) // Return a successful response or an error.
} // End of pageFetcher.

type webFetcher struct { // The real HTTP implementation.
	client *http.Client // Shared client that reuses connections.
} // End of webFetcher.

type downloadResult int // Outcome of one download.

const ( // Possible outcomes.
	resultDownloaded downloadResult = iota // The file was saved.
	resultSkipped                          // The file already existed.
	resultFailed                           // The download did not work.
) // End of outcomes.

func newWebFetcher() webFetcher { // Build a client that accepts any TLS certificate.
	transport := http.DefaultTransport.(*http.Transport).Clone()                                   // Keep the standard proxy and timeout settings.
	transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}                              // Do not verify the server certificate.
	return webFetcher{client: &http.Client{Timeout: maximumRequestDuration, Transport: transport}} // Return the configured fetcher.
} // End of newWebFetcher.

func (fetcher webFetcher) fetch(requestContext context.Context, address string, startByte int64) (*http.Response, error) { // Request a URL with retries.
	attemptNumber := 0  // Count the attempts made.
	var lastError error // Remember the most recent problem.
retryRequest: // Jump target for another attempt.
	attemptNumber++                                                                                   // Start the next attempt.
	slog.Debug("sending request", "url", address, "attempt", attemptNumber)                           // Log the request.
	request, requestError := http.NewRequestWithContext(requestContext, http.MethodGet, address, nil) // Build a cancellable GET request.
	if requestError != nil {                                                                          // The URL was invalid.
		return nil, fmt.Errorf("build request: %w", requestError) // Report it.
	} // End of build check.
	request.Header.Set("User-Agent", userAgent)       // Send the browser identity.
	request.Header.Set("Accept-Encoding", "identity") // Ask for uncompressed bytes so sizes and offsets match.
	if startByte > 0 {                                // Part of the file is already saved.
		request.Header.Set("Range", fmt.Sprintf("bytes=%d-", startByte)) // Ask only for the rest.
	} // End of range check.
	response, responseError := fetcher.client.Do(request) // Perform the request.
	if responseError != nil {                             // A network problem occurred.
		lastError = responseError // Keep the error.
	} else { // The server answered.
		slog.Debug("received response", "url", address, "status", response.StatusCode, "bytes", response.ContentLength) // Log the answer.
		switch response.StatusCode {                                                                                    // Decide by status code.
		case http.StatusOK, http.StatusPartialContent, http.StatusRequestedRangeNotSatisfiable: // Full file, remainder, or nothing left.
			return response, nil // Hand the open response to the caller.
		case http.StatusTooManyRequests: // The server asked us to slow down.
			slog.Debug("rate limited by server", "url", address) // Note the reason.
			fallthrough                                          // Treat it like a temporary server error.
		case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout: // Temporary failures.
			lastError = fmt.Errorf("temporary status %s", response.Status) // Keep the error.
			response.Body.Close()                                          // Free the connection before retrying.
		default: // Permanent failure such as 403 or 404.
			response.Body.Close()                                           // Free the connection.
			return nil, fmt.Errorf("unexpected status %s", response.Status) // Give up immediately.
		} // End of status switch.
	} // End of response check.
	if attemptNumber < maximumAttempts { // Attempts remain.
		slog.Debug("will retry", "url", address, "error", lastError)                                                             // Log the retry.
		if waitError := pause(requestContext, time.After(time.Duration(attemptNumber)*delayBetweenAttempts)); waitError != nil { // Wait before retrying.
			return nil, waitError // The user interrupted.
		} // End of wait.
		goto retryRequest // Try again.
	} // End of retry check.
	return nil, fmt.Errorf("gave up after %d attempts: %w", attemptNumber, lastError) // Report the final failure.
} // End of fetch.

func pause(requestContext context.Context, timer <-chan time.Time) error { // Wait for a timer or an interrupt.
	select { // Whichever happens first.
	case <-requestContext.Done(): // The user interrupted.
		return requestContext.Err() // Report it.
	case <-timer: // The delay passed.
		return nil // Carry on.
	} // End of select.
} // End of pause.

func shortHash(text string) string { // Make a short fingerprint of a string.
	digest := sha256.Sum256([]byte(text)) // Hash the text.
	return fmt.Sprintf("%x", digest[:4])  // Return eight hex characters.
} // End of shortHash.

func addSuffix(fileName string, address string) string { // Append a fingerprint and respect the length limit.
	extension := filepath.Ext(fileName)                    // Keep the original extension.
	baseName := strings.TrimSuffix(fileName, extension)    // Remove it for now.
	suffix := "_" + shortHash(address) + extension         // Build the new ending.
	for len(baseName)+len(suffix) > maximumFileNameBytes { // While the name is too long.
		_, characterSize := utf8.DecodeLastRuneInString(baseName) // Measure the last character.
		baseName = baseName[:len(baseName)-characterSize]         // Remove that whole character.
	} // End of shortening.
	return baseName + suffix // Join the parts.
} // End of addSuffix.

func cleanFileName(fileName string) string { // Allow only a-z, 0-9 and single inner underscores, plus ".pdf".
	var builder strings.Builder                                                                       // Collects the new name.
	separatorNeeded := false                                                                          // An underscore is waiting to be written.
	for _, character := range strings.ToLower(strings.TrimSuffix(fileName, filepath.Ext(fileName))) { // Visit each character.
		if !(character >= 'a' && character <= 'z' || character >= '0' && character <= '9') { // Not an English letter or digit.
			separatorNeeded = builder.Len() > 0 // Remember one underscore, but never at the start.
			continue                            // Leave the character out.
		} // End of allowed check.
		if separatorNeeded { // Words need separating.
			builder.WriteByte('_')  // Write exactly one underscore.
			separatorNeeded = false // It has been written.
		} // End of separator check.
		builder.WriteRune(character) // Keep the letter or digit.
	} // End of character loop.
	baseName := builder.String() // Finished base name.
	if baseName == "" {          // Nothing usable remained.
		baseName = "document_" + shortHash(fileName) // Use a unique fallback.
	} // End of empty check.
	if len(baseName) > maximumFileNameBytes-20 { // Too long.
		baseName = strings.TrimRight(baseName[:maximumFileNameBytes-20], "_") + "_" + shortHash(fileName) // Shorten and keep unique.
	} // End of length check.
	return baseName + ".pdf" // Add the extension.
} // End of cleanFileName.

func extractDocumentLinks(pageAddress *url.URL, pageContent string) []documentLink { // Find PDF links in one page.
	var documentLinks []documentLink                                                // Collected results.
	for _, match := range hyperlinkPattern.FindAllStringSubmatch(pageContent, -1) { // Visit every href.
		reference := strings.TrimSpace(html.UnescapeString(match[1] + match[2])) // Use whichever quote style matched.
		parsedReference, parseError := url.Parse(reference)                      // Parse the link.
		if parseError != nil {                                                   // The link is malformed.
			slog.Debug("ignoring malformed link", "link", reference, "error", parseError) // Log it.
			continue                                                                      // Move to the next link.
		} // End of parse check.
		absoluteAddress := pageAddress.ResolveReference(parsedReference) // Turn relative links into full URLs.
		absoluteAddress.Fragment = ""                                    // Page anchors do not change the file.
		if !strings.EqualFold(path.Ext(absoluteAddress.Path), ".pdf") {  // Not a PDF.
			continue // Ignore it.
		} // End of extension check.
		absoluteAddress.RawPath = ""                        // Encode every link the same way so duplicates match.
		fileName := strings.Map(func(character rune) rune { // Clean the decoded file name.
			if strings.ContainsRune(`<>:"/\|?*`, character) || character < ' ' { // Unsafe on some systems.
				return '_' // Replace it.
			} // End of unsafe check.
			return character // Keep safe characters, including Cyrillic.
		}, path.Base(absoluteAddress.Path)) // Take the last part of the path.
		if len(fileName) > maximumFileNameBytes { // The name is too long for the disk.
			fileName = addSuffix(fileName, absoluteAddress.String()) // Shorten it uniquely.
		} // End of length check.
		documentLinks = append(documentLinks, documentLink{address: absoluteAddress.String(), fileName: cleanFileName(fileName), oldFileName: fileName}) // Store the link.
	} // End of link loop.
	return documentLinks // Give the results back.
} // End of extractDocumentLinks.

func collectDocumentLinks(requestContext context.Context, fetcher pageFetcher, pageAddresses []string) ([]documentLink, int) { // Scrape all pages.
	var allLinks []documentLink                // Unique links in page order.
	seenAddresses := map[string]bool{}         // URLs already collected.
	nameCounts := map[string]int{}             // How many URLs share each file name.
	failedPages := 0                           // Pages that could not be read.
	for _, rawAddress := range pageAddresses { // Visit each category page.
		if requestContext.Err() != nil { // The user interrupted.
			break // Stop scraping.
		} // End of cancel check.
		pageAddress, parseError := url.Parse(rawAddress) // Parse the page URL.
		if parseError != nil {                           // The URL is invalid.
			slog.Error("invalid page address", "url", rawAddress, "error", parseError) // Log it.
			failedPages++                                                              // Count the failure.
			continue                                                                   // Try the next page.
		} // End of parse check.
		response, fetchError := fetcher.fetch(requestContext, rawAddress, 0) // Download the page.
		if fetchError == nil && response.StatusCode != http.StatusOK {       // A page must arrive whole.
			response.Body.Close()                                            // Release the connection.
			fetchError = fmt.Errorf("unexpected status %s", response.Status) // Treat it as a failure.
		} // End of page status check.
		if fetchError != nil { // The page failed.
			slog.Error("could not fetch page", "url", rawAddress, "error", fetchError) // Log it.
			failedPages++                                                              // Count the failure.
			continue                                                                   // Try the next page.
		} // End of fetch check.
		pageContent, readError := io.ReadAll(response.Body) // Read the whole HTML.
		response.Body.Close()                               // Release the connection.
		if readError != nil {                               // Reading was interrupted.
			slog.Error("could not read page", "url", rawAddress, "error", readError) // Log it.
			failedPages++                                                            // Count the failure.
			continue                                                                 // Try the next page.
		} // End of read check.
		pageLinks := extractDocumentLinks(pageAddress, string(pageContent))        // Find the PDFs.
		slog.Debug("scanned page", "url", rawAddress, "pdf_links", len(pageLinks)) // Log the count.
		for _, link := range pageLinks {                                           // Check each link.
			if seenAddresses[link.address] { // Already listed.
				slog.Debug("duplicate link", "url", link.address) // Log it.
				continue                                          // Do not add it twice.
			} // End of duplicate check.
			seenAddresses[link.address] = true                     // Remember the URL.
			nameCounts[link.fileName]++                            // Count the new name.
			nameCounts["old:"+strings.ToLower(link.oldFileName)]++ // Count the old name.
			allLinks = append(allLinks, link)                      // Add it to the list.
		} // End of page link loop.
	} // End of page loop.
	for index, link := range allLinks { // Resolve name clashes.
		plainName := link.fileName                                                                                // The cleaned name alone.
		allLinks[index].fileName = strings.TrimSuffix(plainName, ".pdf") + "_" + shortHash(link.address) + ".pdf" // The same link always gives the same name.
		if nameCounts[plainName] == 1 && failedPages == 0 {                                                       // Only one link could own the earlier file.
			allLinks[index].plainFileName = plainName // Allow it to be renamed.
		} // End of earlier name check.
		if nameCounts["old:"+strings.ToLower(link.oldFileName)] > 1 { // They also shared the old name.
			allLinks[index].oldFileName = addSuffix(link.oldFileName, link.address) // Recreate the old unique name.
		} // End of old name check.
	} // End of clash loop.
	return allLinks, failedPages // Return links and page failures.
} // End of collectDocumentLinks.

var errPermanent = errors.New("not retryable") // Marks failures that resuming cannot fix.

func transferPart(requestContext context.Context, fetcher pageFetcher, partPath string, address string) (bool, error) { // Fetch as much of a file as possible; true means complete.
	var startByte int64                                                // Bytes already saved.
	if information, statError := os.Stat(partPath); statError == nil { // A partial file exists.
		startByte = information.Size() // Continue after its last byte.
	} else if !errors.Is(statError, fs.ErrNotExist) { // The check itself failed.
		return false, fmt.Errorf("check partial file: %w", statError) // Report it.
	} // End of partial check.
	response, fetchError := fetcher.fetch(requestContext, address, startByte) // Request the missing bytes.
	if fetchError != nil {                                                    // The request failed.
		return false, errors.Join(errPermanent, fetchError) // fetch has already retried.
	} // End of fetch check.
	defer response.Body.Close()                  // Close the body when finished.
	bodyReader := bufio.NewReader(response.Body) // Allow peeking at the start.
	openFlags := os.O_CREATE | os.O_WRONLY       // Create or open for writing.
	totalBytes := response.ContentLength         // Full size for a normal response; -1 if unknown.
	switch response.StatusCode {                 // Decide where the data belongs.
	case http.StatusRequestedRangeNotSatisfiable: // Nothing exists past our offset.
		if response.Header.Get("Content-Range") == fmt.Sprintf("bytes */%d", startByte) { // The partial file is already whole.
			return true, nil // Finished.
		} // End of size check.
		return false, errors.Join(errors.New("partial file does not match server, starting again"), os.Remove(partPath)) // Discard it.
	case http.StatusPartialContent: // The server resumed.
		var firstByte, lastByte int64                                                                                                                                           // Range boundaries.
		if _, scanError := fmt.Sscanf(response.Header.Get("Content-Range"), "bytes %d-%d/%d", &firstByte, &lastByte, &totalBytes); scanError != nil || firstByte != startByte { // Unexpected range.
			return false, fmt.Errorf("unexpected content range %q", response.Header.Get("Content-Range")) // Refuse to corrupt the file.
		} // End of range validation.
		openFlags |= os.O_APPEND // Add to the end.
	default: // The server sent the whole file.
		header, peekError := bodyReader.Peek(4)           // Read the file signature.
		if peekError != nil || string(header) != "%PDF" { // Probably an error page.
			return false, fmt.Errorf("%w: response is not a PDF (starts with %q)", errPermanent, header) // Reject it.
		} // End of signature check.
		openFlags |= os.O_TRUNC // Overwrite any old partial data.
	} // End of status switch.
	partFile, openError := os.OpenFile(partPath, openFlags, 0o644) // Open the partial file.
	if openError != nil {                                          // It could not be opened.
		return false, fmt.Errorf("open partial file: %w", openError) // Report it.
	} // End of open check.
	_, copyError := io.Copy(partFile, bodyReader)                                               // Stream data; whatever arrives is kept.
	information, statError := partFile.Stat()                                                   // Measure the result.
	if joinedError := errors.Join(copyError, statError, partFile.Close()); joinedError != nil { // The transfer was interrupted.
		return false, fmt.Errorf("transfer: %w", joinedError) // The caller will resume.
	} // End of transfer check.
	if totalBytes >= 0 && information.Size() != totalBytes { // Some bytes are still missing.
		return false, fmt.Errorf("have %d of %d bytes", information.Size(), totalBytes) // The caller will resume.
	} // End of size check.
	return true, nil // The file is complete.
} // End of transferPart.

func downloadDocument(requestContext context.Context, fetcher pageFetcher, directory string, link documentLink) (downloadResult, error) { // Save one PDF, resuming when cut off.
	destination := filepath.Join(directory, link.fileName)                       // Final location.
	for _, earlierName := range []string{link.oldFileName, link.plainFileName} { // Rename files saved by earlier versions.
		for _, ending := range []string{"", ".part"} { // Complete and partial files.
			if earlierName == "" { // No earlier name is known.
				continue // Nothing to rename.
			} // End of name check.
			if _, newError := os.Stat(destination + ending); !errors.Is(newError, fs.ErrNotExist) { // Never overwrite a file.
				continue // Keep the current one.
			} // End of free name check.
			renameError := os.Rename(filepath.Join(directory, earlierName)+ending, destination+ending) // Move the earlier file.
			if renameError != nil && !errors.Is(renameError, fs.ErrNotExist) {                         // A missing earlier file is normal.
				return resultFailed, fmt.Errorf("rename old file: %w", renameError) // Report real problems.
			} // End of rename check.
		} // End of ending loop.
	} // End of migration.
	fileInformation, statError := os.Stat(destination) // Check the disk BEFORE sending any request.
	switch {                                           // Decide what the check means.
	case statError == nil && fileInformation.Size() > 0: // A non-empty file exists.
		return resultSkipped, nil // No request is sent.
	case statError != nil && !errors.Is(statError, fs.ErrNotExist): // The check itself failed.
		return resultFailed, fmt.Errorf("check existing file: %w", statError) // Report it.
	} // End of existence check.
	partPath := destination + ".part"                    // Unfinished data survives between runs.
	var largestSize int64                                // Most data held so far.
	stalledAttempts := 0                                 // Attempts in a row without progress.
	var lastError error                                  // Most recent problem.
	for attemptNumber := range maximumTransferAttempts { // Keep resuming.
		complete, transferError := transferPart(requestContext, fetcher, partPath, link.address) // Get the next piece.
		if complete {                                                                            // Everything arrived.
			if renameError := os.Rename(partPath, destination); renameError != nil { // Publish the complete file.
				return resultFailed, fmt.Errorf("rename file: %w", renameError) // Report it.
			} // End of rename check.
			slog.Debug("saved file", "path", destination) // Log success.
			return resultDownloaded, nil                  // Report success.
		} // End of completion check.
		lastError = transferError                                                                              // Remember why it stopped.
		stalledAttempts++                                                                                      // Assume no progress.
		if information, sizeError := os.Stat(partPath); sizeError == nil && information.Size() > largestSize { // New data arrived.
			largestSize = information.Size() // Record the progress.
			stalledAttempts = 0              // Reset the counter.
		} // End of progress check.
		slog.Debug("transfer incomplete", "file", link.fileName, "attempt", attemptNumber+1, "saved_bytes", largestSize, "error", transferError) // Log it.
		if errors.Is(transferError, errPermanent) || stalledAttempts >= maximumStalledAttempts {                                                 // Retrying would not help.
			break // Stop trying.
		} // End of stall check.
		if waitError := pause(requestContext, time.After(delayBetweenDownloads)); waitError != nil { // Wait before resuming.
			return resultFailed, waitError // The user interrupted.
		} // End of wait.
	} // End of resume loop.
	return resultFailed, lastError // Report the final problem.
} // End of downloadDocument.

func run(requestContext context.Context, fetcher pageFetcher, directory string, pageAddresses []string) error { // Coordinate the whole job.
	if directoryError := os.MkdirAll(directory, 0o755); directoryError != nil { // Make the output folder.
		return fmt.Errorf("create directory: %w", directoryError) // Report it.
	} // End of folder check.
	links, failedPages := collectDocumentLinks(requestContext, fetcher, pageAddresses)   // Find all PDFs.
	slog.Info("links collected", "unique_pdfs", len(links), "failed_pages", failedPages) // Summarise the scan.
	totals := map[downloadResult]int{}                                                   // Count each outcome.
	for _, link := range links {                                                         // Download the PDFs one at a time.
		if requestContext.Err() != nil { // The user interrupted.
			break // Stop downloading.
		} // End of cancel check.
		slog.Debug("processing", "url", link.address)                                       // Log the job.
		result, downloadError := downloadDocument(requestContext, fetcher, directory, link) // Download or skip.
		totals[result]++                                                                    // Add to the matching count.
		switch result {                                                                     // Log and pause by outcome.
		case resultSkipped: // Already present.
			slog.Debug("skipped existing file", "file", link.fileName) // No request, so no pause.
		case resultFailed: // Something went wrong.
			slog.Error("download failed", "url", link.address, "error", downloadError) // Log it.
		default: // Downloaded.
			if waitError := pause(requestContext, time.After(delayBetweenDownloads)); waitError != nil { // Pause politely.
				slog.Debug("pause interrupted", "error", waitError) // Log the interruption.
			} // End of pause.
		} // End of outcome switch.
	} // End of download loop.
	slog.Info("finished", "downloaded", totals[resultDownloaded], "skipped", totals[resultSkipped], "failed", totals[resultFailed]) // Final summary.
	if requestContext.Err() != nil {                                                                                                // The run was interrupted.
		return requestContext.Err() // Report that.
	} // End of interrupt check.
	if failedPages > 0 || totals[resultFailed] > 0 { // Something was missed.
		return fmt.Errorf("%d pages and %d downloads failed; run again to retry", failedPages, totals[resultFailed]) // Say how to recover.
	} // End of failure check.
	return nil // Everything worked.
} // End of run.

func main() { // Program entry point.
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug}))) // Log everything at debug level.
	requestContext, stopListening := signal.NotifyContext(context.Background(), os.Interrupt)               // Cancel on Ctrl+C.
	fetcher := newWebFetcher()                                                                              // Create the HTTP client.
	runError := run(requestContext, fetcher, downloadDirectory, categoryPageAddresses)                      // Do the work.
	stopListening()                                                                                         // Restore normal signal handling.
	if runError != nil {                                                                                    // The run had problems.
		slog.Error("run ended with errors", "error", runError) // Log them.
		os.Exit(1)                                             // Exit with a failure code.
	} // End of error check.
} // End of main.
