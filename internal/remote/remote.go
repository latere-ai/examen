// SPDX-FileCopyrightText: 2026 Latere AI
// SPDX-License-Identifier: Apache-2.0

// Package remote is what Examen's clients of other services share: the
// error of a call without the service's address, and the reading of JSON
// Examen did not write.
package remote

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"net"
	"net/url"
)

// ForeignJSON reads JSON a person's command, an agent or a model wrote, such
// as a check's stdout, an event's payload or a tool's input: a repeated
// member keeps its last value, bytes that are not UTF-8 read as U+FFFD and
// a member name matches in any letter case.
var ForeignJSON = json.JoinOptions(
	jsontext.AllowDuplicateNames(true),
	jsontext.AllowInvalidUTF8(true),
	json.MatchCaseInsensitiveNames(true),
)

// Scrub is a call's error without the service's address: a *url.Error
// carries the URL, and a *net.OpError the host and the port.
func Scrub(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		err = ue.Err
	}
	var op *net.OpError
	if errors.As(err, &op) && op.Err != nil {
		return op.Err
	}
	return err
}

// Unreached reports whether a call's error is a failure to connect, so the
// service did not get the request.
func Unreached(err error) bool {
	var op *net.OpError
	return errors.As(err, &op) && op.Op == "dial"
}
