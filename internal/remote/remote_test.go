// SPDX-FileCopyrightText: 2026 Latere AI
// SPDX-License-Identifier: Apache-2.0

package remote

import (
	"encoding/json/v2"
	"errors"
	"io"
	"net"
	"net/url"
	"strings"
	"syscall"
	"testing"
)

// A call's error keeps its cause and loses the address it was sent to.
func TestScrub(t *testing.T) {
	dial := &net.OpError{Op: "dial", Net: "tcp", Addr: &net.TCPAddr{IP: net.IPv4(10, 0, 0, 7), Port: 8443}, Err: syscall.ECONNREFUSED}
	for _, c := range []struct{ err, cause error }{
		{io.EOF, io.EOF},
		{&url.Error{Op: "Get", URL: "http://core.internal/x", Err: io.EOF}, io.EOF},
		{dial, syscall.ECONNREFUSED},
		{&url.Error{Op: "Get", URL: "http://core.internal/x", Err: dial}, syscall.ECONNREFUSED},
	} {
		got := Scrub(c.err)
		if !errors.Is(got, c.cause) || strings.Contains(got.Error(), "core.internal") || strings.Contains(got.Error(), "10.0.0.7") {
			t.Errorf("%v scrubbed is %v", c.err, got)
		}
	}
	if !Unreached(&url.Error{Op: "Get", URL: "http://x", Err: dial}) || Unreached(&net.OpError{Op: "read", Err: io.EOF}) || Unreached(io.EOF) {
		t.Error("a failure to connect is told from another")
	}
}

// Foreign JSON reads whatever its writer made of it.
func TestForeignJSON(t *testing.T) {
	var v struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal([]byte("{\"name\":\"a\",\"NAME\":\"b\xff\"}"), &v, ForeignJSON); err != nil || v.Name != "b\ufffd" {
		t.Errorf("read %q %v", v.Name, err)
	}
}
