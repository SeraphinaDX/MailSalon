// SPDX-License-Identifier: GPL-3.0-only

package mimeutil

import (
	"strings"
	"testing"
)

func TestDamagedMailIsStillReadable(t *testing.T) {
	const mixed = "Content-Type: multipart/mixed; boundary=x\n\n--x\nContent-Type: text/plain\n"
	cases := map[string]string{
		"missing closing boundary": mixed + "\nhello\n",
		"junk after base64":        "Content-Transfer-Encoding: base64\n\naGVsbG8=\n-- \nlist footer\n",
		"bad quoted-printable":     "Content-Transfer-Encoding: quoted-printable\n\nhello \x01=\x01 world\n",
		"bad part in multipart":    mixed + "Content-Transfer-Encoding: quoted-printable\n\nhello =\x01\n--x--\n",
		"mislabelled base64":       "Content-Transfer-Encoding: base64\n\nhello, not encoded!\n",
	}
	for name, source := range cases {
		p, err := ParseBytes([]byte(strings.ReplaceAll(source, "\n", "\r\n")))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if !strings.Contains(p.Body, "hello") || len(p.Warnings) == 0 {
			t.Errorf("%s: body=%q warnings=%q", name, p.Body, p.Warnings)
		}
	}
}

func TestAttachedEmailIsKept(t *testing.T) {
	source := "Content-Type: multipart/mixed; boundary=x\n\n--x\nContent-Type: message/rfc822\n\nSubject: inner\n\nforwarded text\n--x--\n"
	p, err := ParseBytes([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Attachments) != 1 || p.Attachments[0].Filename != "forwarded-message.eml" || !strings.Contains(string(p.Attachments[0].Data), "forwarded text") || len(p.Warnings) != 0 {
		t.Fatalf("attachments=%+v warnings=%q", p.Attachments, p.Warnings)
	}
}
