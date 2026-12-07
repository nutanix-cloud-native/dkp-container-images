package image

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseReportPreservesRawJSONAndExtractsVulns(t *testing.T) {
	raw := []byte(`{"SchemaVersion":2,"Results":[{"Target":"alpine","Vulnerabilities":[{"VulnerabilityID":"CVE-2026-0002","PkgName":"ssl","InstalledVersion":"1.0","Severity":"CRITICAL"},{"VulnerabilityID":"CVE-2026-0001","PkgName":"busybox","InstalledVersion":"1.36","Severity":"HIGH"}]}]}`)

	report, err := parseReport(raw)
	require.NoError(t, err)
	assert.Len(t, report.Vulnerabilities(), 2)
	assert.Equal(t, []string{
		"CVE-2026-0001-busybox-1.36",
		"CVE-2026-0002-ssl-1.0",
	}, VulnerabilitiesIdsSorted(report.Vulnerabilities()))

	outPath := filepath.Join(t.TempDir(), "report.json")
	require.NoError(t, report.WriteTo(outPath))

	written, err := os.ReadFile(outPath)
	require.NoError(t, err)
	assert.Equal(t, raw, written)
}

func TestScanFlagsUsePkgTypesAndVulnScanner(t *testing.T) {
	assert.NotContains(t, ScanFixableOS, "--vuln-type")
	assert.Contains(t, ScanFixableOS, "--pkg-types")
	assert.Contains(t, ScanFixableOS, "--scanners")
	assert.NotContains(t, ScanAllOS, "--vuln-type")
	assert.Contains(t, ScanAllOS, "--pkg-types")
	assert.Contains(t, ScanAllOS, "--scanners")
}
