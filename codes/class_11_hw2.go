package main

// import (
// 	"bytes"
// 	"fmt"
// 	"golang.org/x/net/html"
// 	"os"
// 	"strings"
// )

// var raw = `
// <!DOCTYPE html>
// <html>
// 	<body>
// 	<h1>My First Heading</h1>
// 		<p>My first paragraph.</p>
// 		<p>HTML images are defined with the img tag:</p>
// 		<img src="xxx.jpg" width="104" height="142">
// 	</body>
// </html>`

// func visit(n *html.Node, p_words *int, p_images *int) {

// 	if n.Type == html.TextNode {
// 		*p_words += len(strings.Fields(n.Data))
// 	} else if n.Type == html.ElementNode && n.Data == "img" {
// 		*p_images++
// 	}

// 	for c := n.FirstChild; c != nil; c = c.NextSibling {
// 		visit(c, p_words, p_images)
// 	}
// }

// func countWordsAndImages(doc *html.Node) (int, int) {
// 	var words, images int

// 	visit(doc, &words, &images)

// 	return words, images
// }
func hw2() {
	// 	doc, err := html.Parse(bytes.NewReader([]byte(raw)))

	// 	if err != nil {
	// 		fmt.Fprintf(os.Stderr, "parse failed: %s\n", err)
	// 		os.Exit(-1)
	// 	}

	// 	words, pics := countWordsAndImages(doc)

	// 	fmt.Printf("%d words and %d images\n", words, pics)
}
