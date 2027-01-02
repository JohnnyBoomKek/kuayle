package mcp

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"mime/multipart"
	"net/url"
	"strings"
	"unicode"
)

// Convert the bounded JSON-RPC message to the form the upload route expects.
// The route checks team visibility and inspects the actual file type.
func uploadBody(args map[string]json.RawMessage) ([]byte, string, url.Values, string) {
	var team, name, encoded string
	if json.Unmarshal(args["team_id"], &team) != nil || team == "" {
		return nil, "", nil, "team_id is required."
	}
	if json.Unmarshal(args["filename"], &name) != nil || strings.TrimSpace(name) == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\") || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return nil, "", nil, "Provide a filename without a path or control characters."
	}
	if json.Unmarshal(args["content_base64"], &encoded) != nil {
		return nil, "", nil, "content_base64 must be a base64 string."
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(data) == 0 {
		return nil, "", nil, "Provide non-empty standard base64 content."
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", name)
	if err == nil {
		_, err = part.Write(data)
	}
	if err != nil || writer.Close() != nil {
		return nil, "", nil, "Could not prepare the upload."
	}
	return body.Bytes(), writer.FormDataContentType(), url.Values{"team_id": {team}}, ""
}

// Kuayle's editor accepts HTML for relative asset URLs. Also provide standard
// Markdown for clients that support relative links and image syntax.
func withAttachmentLinks(payload []byte) []byte {
	var asset map[string]string
	if json.Unmarshal(payload, &asset) != nil || asset["url"] == "" {
		return payload
	}
	name, href := asset["filename"], asset["url"]
	label := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsNumber(r) || strings.ContainsRune(" ._-", r) {
			return r
		}
		return '_'
	}, name)
	asset["markdown"] = fmt.Sprintf("[%s](%s)", label, href)
	if strings.HasPrefix(asset["content_type"], "image/") {
		asset["markdown"] = "!" + asset["markdown"]
		asset["html"] = fmt.Sprintf(`<img src="%s" alt="%s">`, html.EscapeString(href), html.EscapeString(name))
	} else {
		asset["html"] = fmt.Sprintf(`<a href="%s">%s</a>`, html.EscapeString(href), html.EscapeString(name))
	}
	result, _ := json.Marshal(asset)
	return result
}
