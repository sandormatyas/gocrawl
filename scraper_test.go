package main

import (
	"encoding/json"
	"net/url"
	"reflect"
	"slices"
	"testing"
)

func TestGetH1FromHTML(t *testing.T) {
	tests := []struct {
		name      string
		inputHTML string
		expected  string
	}{
		{
			name: "returns <h1> successfully",
			inputHTML: `<html>
			<h1>Hello there</h1>
			</html>`,
			expected: "Hello there",
		},
		{
			name: "returns empty string if <h1> is missing",
			inputHTML: `<html>
			<h2>I'm not the tag you're looking for</h2>
			</html>`,
			expected: "",
		},
		{
			name: "returns combined contents of multilpe <h1>",
			inputHTML: `<html>
			<h1>Hello</h1>
			<h1>There</h1>
			</html>`,
			expected: "HelloThere",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getH1FromHTML(tc.inputHTML)
			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected <h1>: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetFirstParagraphFromHTML(t *testing.T) {
	tests := []struct {
		name      string
		inputHTML string
		expected  string
	}{
		{
			name: "returns <p> successfully",
			inputHTML: `<html><body>
			<p>Hello there</p>
			</body></html>`,
			expected: "Hello there",
		},
		{
			name: "returns empty string if <p> is missing",
			inputHTML: `<html><body>
			<h2>I'm not the tag you're looking for</h2>
			</body></html>`,
			expected: "",
		},
		{
			name: "gets first <p> if there's multiple",
			inputHTML: `
			<html><body>
				<main>
					<p>Marco!</p>
					<p>Polo!</p>
				</main>
			</body></html>`,
			expected: "Marco!",
		},
		{
			name: "prioritize <p> inside <main> tag",
			inputHTML: `
			<html><body>
				<p>Ignore me</p>
				<main>
					<p>Marco!</p>
					<p>Polo!</p>
				</main>
			</body></html>`,
			expected: "Marco!",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getFirstParagraphFromHTML(tc.inputHTML)
			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected <p>: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetURLsFromHTML(t *testing.T) {
	tests := []struct {
		name         string
		inputBaseUrl string
		inputHTML    string
		expected     []string
	}{
		{
			name:         "all urls found",
			inputBaseUrl: "https://www.mysite.com",
			inputHTML: `<html><body><main>
			<a href="https://www.mysite.com">Home</a>
			<a href="https://www.mysite.com/login">Login</a>
			<p>Please don't actually click the links</p>
			</main></body></html>`,
			expected: []string{"https://www.mysite.com", "https://www.mysite.com/login"},
		},
		{
			name:         "all urls are absolute",
			inputBaseUrl: "https://www.mysite.com",
			inputHTML: `<html><body><main>
			<a href="https://www.mysite.com">Home</a>
			<a href="/login">Login</a>
			<p>Please don't actually click the links</p>
			</main></body></html>`,
			expected: []string{"https://www.mysite.com", "https://www.mysite.com/login"},
		},
		{
			name:         "returns valid urls if baseURL contains trailing slash",
			inputBaseUrl: "https://www.mysite.com/",
			inputHTML: `<html><body><main>
			<a href="https://www.mysite.com">Home</a>
			<a href="/login">Login</a>
			<p>Please don't actually click the links</p>
			</main></body></html>`,
			expected: []string{"https://www.mysite.com", "https://www.mysite.com/login"},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			baseUrl, err := url.Parse(tc.inputBaseUrl)
			if err != nil {
				t.Errorf("Error parsing test baseUrl")
			}

			actual, err := getURLsFromHTML(tc.inputHTML, baseUrl)
			if err != nil {
				t.Errorf("Test %v - %s FAIL: unknown error: %s", i, tc.name, err)
			}
			if len(actual) != len(tc.expected) {
				t.Errorf("Test %v - %s FAIL: expected url(s): %v, actual: %v", i, tc.name, tc.expected, actual)
				return
			}

			slices.Sort(actual)
			slices.Sort(tc.expected)

			marshaledActual, err := json.Marshal(actual)
			if err != nil {
				t.Errorf("Test %v - %s FAIL: unknown error: %s", i, tc.name, err)
			}

			marshaledExpected, err := json.Marshal(tc.expected)
			if err != nil {
				t.Errorf("Test %v - %s FAIL: unknown error: %s", i, tc.name, err)
			}

			if string(marshaledActual) != string(marshaledExpected) {
				t.Errorf("Test %v - %s FAIL: expected url(s): %v, actual: %v", i, tc.name, tc.expected, actual)
			}

		})
	}
}

func TestGetImagesFromHTML(t *testing.T) {
	tests := []struct {
		name         string
		inputBaseUrl string
		inputHTML    string
		expected     []string
	}{
		{
			name:         "all image urls found",
			inputBaseUrl: "https://www.mysite.com",
			inputHTML: `<html><body><main>
			<img src="https://www.mysite.com/logo.png">
			<img src="https://www.mysite.com/mascot.png">
			<p>How do you like our mascot?</p>
			</main></body></html>`,
			expected: []string{"https://www.mysite.com/logo.png", "https://www.mysite.com/mascot.png"},
		},
		{
			name:         "all image urls are absolute",
			inputBaseUrl: "https://www.mysite.com",
			inputHTML: `<html><body><main>
			<img src="https://www.mysite.com/logo.png">
			<img src="/mascot.png">
			<p>How do you like our mascot?</p>
			</main></body></html>`,
			expected: []string{"https://www.mysite.com/logo.png", "https://www.mysite.com/mascot.png"},
		},
		{
			name:         "returns valid urls if baseURL contains trailing slash",
			inputBaseUrl: "https://www.mysite.com/",
			inputHTML: `<html><body><main>
			<img src="https://www.mysite.com/logo.png">
			<img src="/mascot.png">
			<p>How do you like our mascot?</p>
			</main></body></html>`,
			expected: []string{"https://www.mysite.com/logo.png", "https://www.mysite.com/mascot.png"},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			baseUrl, err := url.Parse(tc.inputBaseUrl)
			if err != nil {
				t.Errorf("Error parsing test baseUrl")
			}

			actual, err := getImagesFromHTML(tc.inputHTML, baseUrl)
			if err != nil {
				t.Errorf("Test %v - %s FAIL: unknown error: %s", i, tc.name, err)
			}
			if len(actual) != len(tc.expected) {
				t.Errorf("Test %v - %s FAIL: expected url(s): %v, actual: %v", i, tc.name, tc.expected, actual)
				return
			}

			slices.Sort(actual)
			slices.Sort(tc.expected)

			marshaledActual, err := json.Marshal(actual)
			if err != nil {
				t.Errorf("Test %v - %s FAIL: unknown error: %s", i, tc.name, err)
			}

			marshaledExpected, err := json.Marshal(tc.expected)
			if err != nil {
				t.Errorf("Test %v - %s FAIL: unknown error: %s", i, tc.name, err)
			}

			if string(marshaledActual) != string(marshaledExpected) {
				t.Errorf("Test %v - %s FAIL: expected url(s): %v, actual: %v", i, tc.name, tc.expected, actual)
			}

		})
	}
}

func TestExtractPageData(t *testing.T) {
	inputBaseUrl := "https://www.mysite.com"
	inputBody := `<html><body>
        <h1>Test Title</h1>
        <p>This is the first paragraph.</p>
        <a href="/link1">Link 1</a>
        <img src="/image1.jpg" alt="Image 1">
    </body></html>`

	actual := extractPageData(inputBody, inputBaseUrl)

	expected := PageData{
		URL:            "https://www.mysite.com",
		H1:             "Test Title",
		FirstParagraph: "This is the first paragraph.",
		OutgoingLinks:  []string{"https://www.mysite.com/link1"},
		ImageURLs:      []string{"https://www.mysite.com/image1.jpg"},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("expected %+v, got %+v", expected, actual)
	}
}
