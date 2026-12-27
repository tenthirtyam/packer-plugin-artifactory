// SPDX-License-Identifier: MPL-2.0
// SPDX-FileCopyrightText: 2026 Ryan Johnson

// Package version defines the plugin version information.
package version

import sdkversion "github.com/hashicorp/packer-plugin-sdk/version"

var (
	// number is the main version number.
	number = "0.1.4"
	// channel is the release channel for the version.
	channel = "dev"
	// metadata is build metadata for the version.
	metadata = ""
	// PluginVersion is the complete version information for the plugin.
	PluginVersion = sdkversion.NewPluginVersion(number, channel, metadata)
)
