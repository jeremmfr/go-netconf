// Go NETCONF Client
//
// Copyright (c) 2013-2018, Juniper Networks, Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package netconf_test

import (
	"bytes"
	"encoding/xml"
	"errors"
	"testing"
	"uuid"

	"github.com/jeremmfr/go-netconf/netconf"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

const msgIDPlaceholder = "00000000-0000-0000-0000-000000000000"

func TestRPCMessage(t *testing.T) {
	tt := []struct {
		name    string
		methods []netconf.RPCMethod
		msg     *netconf.RPCMessage
		xml     []byte
	}{
		{
			name:    "getconfig",
			methods: []netconf.RPCMethod{netconf.MethodGetConfig("running")},
			msg: &netconf.RPCMessage{
				Methods: []netconf.RPCMethod{netconf.RawMethod("<get-config><source><running/></source></get-config>")},
			},
			xml: []byte(`<rpc message-id="00000000-0000-0000-0000-000000000000" xmlns="urn:ietf:params:xml:ns:netconf:base:1.0"><get-config><source><running/></source></get-config></rpc>`),
		},
		{
			name:    "empty",
			methods: []netconf.RPCMethod{},
			msg: &netconf.RPCMessage{
				Methods: []netconf.RPCMethod{},
			},
			xml: []byte(`<rpc message-id="00000000-0000-0000-0000-000000000000" xmlns="urn:ietf:params:xml:ns:netconf:base:1.0"></rpc>`),
		},
	}

	for _, tc := range tt {
		t.Run(tc.name, func(t *testing.T) {
			msg := netconf.NewRPCMessage(tc.methods)
			if !cmp.Equal(msg, tc.msg, cmpopts.IgnoreFields(netconf.RPCMessage{}, "MessageID")) {
				t.Errorf("unexpected rpc message:\n%s", cmp.Diff(tc.msg, msg))
			}

			if _, err := uuid.Parse(msg.MessageID); err != nil {
				t.Errorf("message-id %q is not a valid UUID: %v", msg.MessageID, err)
			}

			xmlOut, err := xml.Marshal(msg)
			if err != nil {
				t.Fatalf("failed to marshal xml: %v", err)
			}

			xmlOut = bytes.Replace(xmlOut, []byte(msg.MessageID), []byte(msgIDPlaceholder), 1)
			if !bytes.Equal(xmlOut, tc.xml) {
				t.Fatalf("unexpected xml output (want %q, got %q)", tc.xml, xmlOut)
			}
		})
	}
}

// TestRPCMessageIDUnique verifies that each RPC message gets a distinct message-id
func TestRPCMessageIDUnique(t *testing.T) {
	first := netconf.NewRPCMessage(nil)
	second := netconf.NewRPCMessage(nil)
	if first.MessageID == second.MessageID {
		t.Errorf("got the same message-id twice: %s", first.MessageID)
	}
}

func TestRPCErrorError(t *testing.T) {
	rpcErr := netconf.RPCError{
		Severity: "lol",
		Message:  "cats",
	}
	expected := "netconf rpc [lol] cats"

	errMsg := rpcErr.Error()
	if errMsg != expected {
		t.Errorf("expected: %s, got: %s", expected, errMsg)
	}
}

func TestMethodLock(t *testing.T) {
	expected := "<lock><target><what.target/></target></lock>"

	mLock := netconf.MethodLock("what.target")
	if mLock.MarshalMethod() != expected {
		t.Errorf("got %s, expected %s", mLock, expected)
	}
}

func TestMethodUnlock(t *testing.T) {
	expected := "<unlock><target><what.target/></target></unlock>"

	mUnlock := netconf.MethodUnlock("what.target")
	if mUnlock.MarshalMethod() != expected {
		t.Errorf("got %s, expected %s", mUnlock, expected)
	}
}

func TestMethodGetConfig(t *testing.T) {
	expected := "<get-config><source><what.target/></source></get-config>"

	mGetConfig := netconf.MethodGetConfig("what.target")
	if mGetConfig.MarshalMethod() != expected {
		t.Errorf("got %s, expected %s", mGetConfig, expected)
	}
}

// replyTransport is a fake Transport that records the sent request
// and returns a fixed reply.
type replyTransport struct {
	sent  []byte
	reply []byte
}

func (rt *replyTransport) Send(data []byte) error {
	rt.sent = data

	return nil
}

func (rt *replyTransport) Receive() ([]byte, error) {
	return rt.reply, nil
}

func (rt *replyTransport) Close() error {
	return nil
}

func (rt *replyTransport) ReceiveHello() (*netconf.HelloMessageReceive, error) {
	return &netconf.HelloMessageReceive{}, nil
}

func (rt *replyTransport) SendHello(*netconf.HelloMessageSend) error {
	return nil
}

var RPCReplytests = []struct {
	rawXML  string
	replyOk bool
}{
	{
		`
<rpc-reply xmlns="urn:ietf:params:xml:ns:netconf:base:1.0" xmlns:junos="http://xml.juniper.net/junos/15.1F4/junos">
<commit-results>
</commit-results>
<ok/>
</rpc-reply>`,
		false,
	},
	{
		`
<rpc-reply xmlns="urn:ietf:params:xml:ns:netconf:base:1.0" xmlns:junos="http://xml.juniper.net/junos/15.1F4/junos">
<commit-results>
<rpc-error>
<error-type>application</error-type>
<error-tag>invalid-value</error-tag>
<error-severity>error</error-severity>
<error-path>[edit]</error-path>
<error-message>mgd: Missing mandatory statement: 'root-authentication'</error-message>
<error-info>
<bad-element>system</bad-element>
</error-info>
</rpc-error>
<rpc-error>
<error-type>protocol</error-type>
<error-tag>operation-failed</error-tag>
<error-severity>error</error-severity>
<error-message>
configuration check-out failed: (missing mandatory statements)
</error-message>
</rpc-error>
</commit-results>
</rpc-reply>`,
		false,
	},
	{
		`
<rpc-reply xmlns="urn:ietf:params:xml:ns:netconf:base:1.0" xmlns:junos="http://xml.juniper.net/junos/16.1R3/junos">
<commit-results>
<rpc-error>
<error-severity>warning</error-severity>
<error-path>[edit protocols]</error-path>
<error-message>mgd: requires 'mpls' license</error-message>
<error-info>
<bad-element>mpls</bad-element>
</error-info>
</rpc-error>
<rpc-error>
<error-severity>warning</error-severity>
<error-path>[edit protocols]</error-path>
<error-message>mgd: requires 'bgp' license</error-message>
<error-info>
<bad-element>bgp</bad-element>
</error-info>
</rpc-error>
<routing-engine junos:style="normal">
<name>fpc0</name>
<commit-check-success/>
</routing-engine>
</commit-results>
<ok/>
</rpc-reply>`,
		false,
	},
}

func TestSessionExecReply(t *testing.T) {
	for _, tc := range RPCReplytests {
		trans := &replyTransport{reply: []byte(tc.rawXML)}
		sess := netconf.NewSession(trans)

		reply, err := sess.Exec(netconf.MethodGetConfig("running"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if reply.RawReply != tc.rawXML {
			t.Errorf("Exec(%q) did not set RawReply to input, got %q", tc.rawXML, reply.RawReply)
		}
		if reply.MessageID == "" ||
			!bytes.Contains(trans.sent, []byte(`message-id="`+reply.MessageID+`"`)) {
			t.Errorf("Exec(%q) did not set message-id of the request, got %q", tc.rawXML, reply.MessageID)
		}
	}
}

func TestSessionExecReplyErrOnWarning(t *testing.T) {
	trans := &replyTransport{reply: []byte(`
<rpc-reply xmlns="urn:ietf:params:xml:ns:netconf:base:1.0">
<rpc-error>
<error-severity>warning</error-severity>
<error-message>statement not found</error-message>
</rpc-error>
<ok/>
</rpc-reply>`)}
	sess := netconf.NewSession(trans)
	sess.ErrOnWarning = true

	_, err := sess.Exec(netconf.MethodGetConfig("running"))
	var rpcErr *netconf.RPCError
	if !errors.As(err, &rpcErr) {
		t.Fatalf("expected *RPCError, got %v", err)
	}
	if rpcErr.Severity != "warning" {
		t.Errorf("expected warning severity, got %q", rpcErr.Severity)
	}
}
