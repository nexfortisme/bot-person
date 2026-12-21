package external

import (
	"encoding/base64"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGeneratedImageFormat(t *testing.T) {
	const gif = "R0lGODlhAQABAIAAAAAAAP///ywAAAAAAQABAAACAUwAOw=="
	result := DalleResponse{Data: []DalleImages{{B64JSON: "data:image/gif;base64," + gif}}}
	file, err := imageResponseToDiscordFile(result)
	if err != nil || file.ContentType != "image/gif" {
		t.Errorf("got %q, error %v", file.ContentType, err)
	}
	for _, invalid := range []string{"data:image/png;base64,", base64.StdEncoding.EncodeToString([]byte("<html>error</html>"))} {
		result.Data[0] = DalleImages{B64JSON: invalid, MediaType: "image/png"}
		if _, err := imageResponseToDiscordFile(result); err == nil {
			t.Errorf("accepted invalid image %q", invalid)
		}
	}
}

func TestBase64ImageEncodings(t *testing.T) {
	for _, encoding := range []*base64.Encoding{base64.URLEncoding, base64.RawURLEncoding, base64.StdEncoding, base64.RawStdEncoding} {
		got, err := decodeBase64Image(encoding.EncodeToString([]byte{255}))
		if err != nil || len(got) != 1 || got[0] != 255 {
			t.Errorf("decoded %v with error %v", got, err)
		}
	}
}

func TestImageEditIntentRequiresExplicitVerdict(t *testing.T) {
	old := llmHTTPClient
	t.Cleanup(func() { llmHTTPClient = old })
	for _, tc := range []struct {
		verdict string
		want    bool
	}{
		{"edit", true}, {"CHAT", false}, {"EDIT or CHAT", false}, {"Editing is not needed.", false},
	} {
		llmHTTPClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			defer req.Body.Close()
			body := `{"choices":[{"message":{"content":"` + tc.verdict + `"}}]}`
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}
		if got := DetectImageEditIntent("example"); got != tc.want {
			t.Errorf("verdict %q gave %v", tc.verdict, got)
		}
	}
}
