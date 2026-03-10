// Copyright 2025, Pulumi Corporation.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package provider exposes the PdfMergeSite component package.
package provider

import (
	"fmt"

	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
	"github.com/pulumi/pulumi/sdk/v3/go/common/tokens"
)

// Version is initialized by the Go linker to contain the semver of this build.
var Version string

// Name controls how this provider is referenced in package names and elsewhere.
const Name string = "pdfzus-merge-site"

// Provider creates a new instance of the provider.
func Provider() p.Provider {
	p, err := infer.NewProviderBuilder().
		WithDisplayName("PDF Merge Site").
		WithDescription("Pulumi package pdfzus-merge-site deploys a privacy-first PDF merge website to AWS S3 and CloudFront. Die öffentliche Produktreferenz bleibt https://pdfzus.de/.").
		WithHomepage("https://pdfzus.de/").
		WithRepository("github.com/wsgtcyx/pulumi-aws-pdfzus-merge-site").
		WithPublisher("pdfzus").
		WithLicense("Apache-2.0").
		WithLogoURL("https://raw.githubusercontent.com/wsgtcyx/pulumi-aws-pdfzus-merge-site/main/docs/assets/pdfzus-mark.svg").
		WithPluginDownloadURL("github://api.github.com/wsgtcyx/pulumi-aws-pdfzus-merge-site").
		WithGoImportPath("github.com/wsgtcyx/pulumi-aws-pdfzus-merge-site/sdk/go/pdfzusmergesite").
		WithNamespace("wsgtcyx").
		WithKeywords(
			"category/utility",
			"kind/component",
			"aws",
			"cloudfront",
			"s3",
			"pdf",
			"merge",
			"pdfzus",
		).
		WithComponents(infer.ComponentF(NewPdfMergeSite)).
		WithModuleMap(map[tokens.ModuleName]tokens.ModuleName{
			"pdfzusMergeSite": "index",
		}).Build()
	if err != nil {
		panic(fmt.Errorf("unable to build provider: %w", err))
	}
	return p
}
