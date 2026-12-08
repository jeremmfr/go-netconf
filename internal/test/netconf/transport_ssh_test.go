// Go NETCONF Client
//
// Copyright (c) 2013-2018, Juniper Networks, Inc. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package netconf_test

import (
	"reflect"
	"testing"

	"github.com/jeremmfr/go-netconf/netconf"
)

func TestSSHConfigPassword(t *testing.T) {
	user := "test"
	password := "testPass"

	res := netconf.SSHConfigPassword(user, password)

	// SSHConfigPassword needs to return ssh.ClientConfig
	scpType := reflect.TypeOf(res).String()
	scpDesiredType := "*ssh.ClientConfig"
	if scpType != scpDesiredType {
		t.Errorf("got type %s, expected %s", scpType, scpDesiredType)
	}

	// User is set and correct
	if res.User != user {
		t.Errorf("got user %s, expected %s", res.User, user)
	}

	// Auth method is password
	authMethodType := reflect.TypeOf(res.Auth[0]).String()
	authMethodDesiredType := "ssh.passwordCallback"
	if authMethodType != authMethodDesiredType {
		t.Errorf("got type %s, expected %s", authMethodType, authMethodDesiredType)
	}
}
