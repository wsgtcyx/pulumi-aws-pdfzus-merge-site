package provider

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateSiteArgs(t *testing.T) {
	domain := "merge.example.de"
	cert := "arn:aws:acm:us-east-1:123456789012:certificate/example"
	zone := "Z123456789"

	require.NoError(t, validateSiteArgs(PdfMergeSiteArgs{}))
	require.NoError(t, validateSiteArgs(PdfMergeSiteArgs{
		CustomDomain:   &domain,
		CertificateArn: &cert,
		HostedZoneId:   &zone,
	}))

	err := validateSiteArgs(PdfMergeSiteArgs{
		CustomDomain: &domain,
	})
	require.ErrorContains(t, err, "certificateArn and hostedZoneId are required")

	err = validateSiteArgs(PdfMergeSiteArgs{
		CertificateArn: &cert,
	})
	require.ErrorContains(t, err, "customDomain is required")
}

func TestSanitizeBucketPrefix(t *testing.T) {
	require.Equal(t, "pdfzus-merge-site", sanitizeBucketPrefix(""))
	require.Equal(t, "bewerbung-2026", sanitizeBucketPrefix(" Bewerbung 2026 "))
	require.Equal(t, "sehr-langer-name-f-r-das-pdfzus-merge", sanitizeBucketPrefix("Sehr langer Name für das pdfzus Merge Site Deployment 2026"))
}
