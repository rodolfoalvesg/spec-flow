package security

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestPolicy(t *testing.T) {
	var input any
	err := json.Unmarshal([]byte(`{
 "list":[{"a/b~c":"private-contact","name":"visible"}],
 "X-API-KEY":"private-api-key",
 "authorization":"Bearer ${env.TOKEN}",
 "session":"private%2Fkey",
 "path":"/users?token=private-query",
 "checks":[
 {"type":"equals","pointer":"/access_token","value":"private-token"},
 {"type":"header_equals","header":"Set-Cookie","value":"private-cookie"}
 ]}`), &input)
	if err != nil {
		t.Fatal(err)
	}

	policy := NewPolicy(Matcher(map[string]string{"KEY": "private/key"}), []string{"/list/0/a~1b~0c"})
	data, err := json.Marshal(policy.Redact(input))
	if err != nil {
		t.Fatal(err)
	}

	text := string(data)
	if strings.Contains(text, "private") || !strings.Contains(text, "visible") || !strings.Contains(text, "${env.TOKEN}") || strings.Count(text, Mask) != 6 {
		t.Fatal("redação incorreta")
	}
}

func TestPointerSyntax(t *testing.T) {
	for _, v := range []string{"name", "/a~", "/a~3", ""} {
		if ValidPointer(v) {
			t.Fatal(v)
		}
	}

	if !ValidPointer("/items/0/a~1b~0c") {
		t.Fatal("pointer válido rejeitado")
	}
}
