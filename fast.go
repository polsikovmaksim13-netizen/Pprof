package main

import (
	"bufio"
	"fmt"
	"hw3/models"
	"io"
	"os"
	"regexp"
	"strings"
)

// вам надо написать более быструю оптимальную этой функции
func FastSearch(out io.Writer) {
	file, err := os.Open(filePath)
	if err != nil {

		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	r := regexp.MustCompile("@")
	androidRegexp := regexp.MustCompile(`Android`)
	msieRegexp := regexp.MustCompile(`MSIE`)
	seenBrowsers := []string{}
	uniqueBrowsers := 0
	var foundUsers strings.Builder

	lines := 0
	for scanner.Scan() {
		line := scanner.Bytes()
		var user models.User
		// fmt.Printf("%v %v\n", err, line)
		err := user.UnmarshalJSON(line)
		if err != nil {
			panic(err)
		}

		isAndroid := false
		isMSIE := false

		browsers := user.Browsers

		for _, browser := range browsers {

			if androidRegexp.MatchString(browser) {
				isAndroid = true
				notSeenBefore := true
				for _, item := range seenBrowsers {
					if item == browser {
						notSeenBefore = false
					}
				}
				if notSeenBefore {
					// log.Printf("SLOW New browser: %s, first seen: %s", browser, user["name"])
					seenBrowsers = append(seenBrowsers, browser)
					uniqueBrowsers++
				}
			}
		}

		for _, browser := range browsers {

			if msieRegexp.MatchString(browser) {
				isMSIE = true
				notSeenBefore := true
				for _, item := range seenBrowsers {
					if item == browser {
						notSeenBefore = false
					}
				}
				if notSeenBefore {
					// log.Printf("SLOW New browser: %s, first seen: %s", browser, user["name"])
					seenBrowsers = append(seenBrowsers, browser)
					uniqueBrowsers++
				}
			}
		}

		if isAndroid && isMSIE {
			email := r.ReplaceAllString(user.Email, " [at] ")
			foundUsers.WriteString(fmt.Sprintf("[%d] %s <%s>\n", lines, user.Name, email))
		}
		lines++
		// log.Println("Android and MSIE user:", user["name"], user["email"])

	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	fmt.Fprintln(out, "found users:\n"+foundUsers.String())
	fmt.Fprintln(out, "Total unique browsers", len(seenBrowsers))

}
