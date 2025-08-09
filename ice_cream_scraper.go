package main

import (
    "bufio"
    "fmt"
    "log"
    "net/http"
    "os"
    "sort"
    "strings"

    "github.com/PuerkitoBio/goquery"
)

// fetchFlavors retrieves the list of ice‑cream flavors from the Scrumptious Arvada
// location page. It uses goquery to parse the HTML and pulls the text from
// every element with the CSS class "item" under the three columns (#roww1,
// #roww2 and #roww3). The function returns a slice of unique flavor names
// sorted alphabetically.
func fetchFlavors(url string) ([]string, error) {
    resp, err := http.Get(url)
    if err != nil {
        return nil, fmt.Errorf("error fetching page: %w", err)
    }
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
    }

    doc, err := goquery.NewDocumentFromReader(resp.Body)
    if err != nil {
        return nil, fmt.Errorf("error parsing HTML: %w", err)
    }

    // Use a map to ensure uniqueness; some flavors may repeat if the site
    // inadvertently lists them more than once.
    flavorSet := make(map[string]struct{})
    // Select each column container explicitly rather than the more generic
    // ``div.item``; this guards against accidentally picking up non‑menu
    // items should the page design change. See the static HTML for reference【699365122618265†L138-L167】.
    selectors := []string{"#roww1 .item", "#roww2 .item", "#roww3 .item"}
    for _, sel := range selectors {
        doc.Find(sel).Each(func(i int, s *goquery.Selection) {
            text := strings.TrimSpace(s.Text())
            if text != "" {
                flavorSet[text] = struct{}{}
            }
        })
    }
    // Convert to a slice and sort for stable ordering.
    flavors := make([]string, 0, len(flavorSet))
    for f := range flavorSet {
        flavors = append(flavors, f)
    }
    sort.Strings(flavors)
    return flavors, nil
}

// readPrevious reads the previously recorded list of flavors from the given
// filename. It returns a map keyed by flavor name for efficient lookup. If
// the file does not exist, the returned map will be empty with no error.
func readPrevious(filename string) (map[string]struct{}, error) {
    prevMap := make(map[string]struct{})
    file, err := os.Open(filename)
    if err != nil {
        if os.IsNotExist(err) {
            // No previous file; return empty map without error
            return prevMap, nil
        }
        return nil, fmt.Errorf("error opening previous file: %w", err)
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        line := strings.TrimSpace(scanner.Text())
        if line != "" {
            prevMap[line] = struct{}{}
        }
    }
    if err := scanner.Err(); err != nil {
        return nil, fmt.Errorf("error reading previous file: %w", err)
    }
    return prevMap, nil
}

// writeFlavors writes the provided list of flavors to the specified file,
// one flavor per line. The file will be replaced if it already exists.
func writeFlavors(filename string, flavors []string) error {
    file, err := os.Create(filename)
    if err != nil {
        return fmt.Errorf("error creating output file: %w", err)
    }
    defer file.Close()
    for _, f := range flavors {
        if _, err := fmt.Fprintln(file, f); err != nil {
            return fmt.Errorf("error writing to output file: %w", err)
        }
    }
    return nil
}

func main() {
    const url = "https://www.scrumptiousco.com/arvada/"
    const prevFile = "previous_flavors.txt"

    // Fetch current list of flavors from the website.
    flavors, err := fetchFlavors(url)
    if err != nil {
        log.Fatalf("Failed to fetch flavors: %v", err)
    }

    // Load previously saved flavors for comparison.
    prevMap, err := readPrevious(prevFile)
    if err != nil {
        log.Fatalf("Failed to read previous flavors: %v", err)
    }

    // Determine which flavors have been added or removed.
    added := make([]string, 0)
    removed := make([]string, 0)
    currentMap := make(map[string]struct{}, len(flavors))
    for _, f := range flavors {
        currentMap[f] = struct{}{}
        if _, exists := prevMap[f]; !exists {
            added = append(added, f)
        }
    }
    for f := range prevMap {
        if _, exists := currentMap[f]; !exists {
            removed = append(removed, f)
        }
    }

    if len(prevMap) == 0 {
        fmt.Println("No previous record found. Stored the current list of flavors.")
    } else if len(added) == 0 && len(removed) == 0 {
        fmt.Println("No changes detected. The list of flavors is identical to the previous run.")
    } else {
        fmt.Println("Changes detected in the ice‑cream list:")
        if len(added) > 0 {
            fmt.Printf("  Added flavors: %s\n", strings.Join(added, ", "))
        }
        if len(removed) > 0 {
            fmt.Printf("  Removed flavors: %s\n", strings.Join(removed, ", "))
        }
    }

    // Persist the current list of flavors for the next run.
    if err := writeFlavors(prevFile, flavors); err != nil {
        log.Fatalf("Failed to write flavors file: %v", err)
    }
}