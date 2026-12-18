package api_test

import (
	"fmt"
	"net/http"

	"github.com/soroworks/soroforge/internal/api"
)

func ExampleNewServer() {
	srv := api.NewServer(":8080", http.NotFoundHandler())
	fmt.Println(srv.Addr, srv.ReadHeaderTimeout > 0)
	// Output: :8080 true
}

func ExampleNewToken() {
	token := api.NewToken("ci", "example-token-long-enough", false)
	readOnly := api.NewToken("dashboard", "example-token-long-enough", true)
	fmt.Println(token.Allows(api.ScopeWrite))
	fmt.Println(readOnly.Allows(api.ScopeWrite))
	// Output:
	// true
	// false
}

func ExampleParseTokens() {
	tokens, err := api.ParseTokens("", "ci:read:example-read-token,deploy:write:example-write-token")
	fmt.Println(err, len(tokens), tokens[0].Allows(api.ScopeWrite), tokens[1].Allows(api.ScopeWrite))
	// Output: <nil> 2 false true
}
