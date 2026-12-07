package image

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"slices"
)

type DetectedVulnerability struct {
	VulnerabilityID  string `json:"VulnerabilityID"`
	PkgName          string `json:"PkgName"`
	InstalledVersion string `json:"InstalledVersion"`
	Severity         string `json:"Severity"`
}

type scanResult struct {
	Vulnerabilities []DetectedVulnerability `json:"Vulnerabilities"`
}

type Report struct {
	Results []scanResult `json:"Results"`
	raw     []byte
}

func parseReport(data []byte) (*Report, error) {
	report := &Report{raw: data}
	if err := json.Unmarshal(data, report); err != nil {
		return nil, err
	}
	return report, nil
}

func (r *Report) WriteTo(path string) error {
	data := r.raw
	if data == nil {
		var err error
		data, err = json.Marshal(r)
		if err != nil {
			return err
		}
	}
	return os.WriteFile(path, data, 0o600)
}

func (r *Report) Vulnerabilities() []DetectedVulnerability {
	vulnerabilities := []DetectedVulnerability{}
	for _, resultClass := range r.Results {
		vulnerabilities = append(vulnerabilities, resultClass.Vulnerabilities...)
	}
	return vulnerabilities
}

func VulnerabilitiesIdsSorted(vulns []DetectedVulnerability) []string {
	result := []string{}
	for _, v := range vulns {
		id := fmt.Sprintf("%s-%s-%s", v.VulnerabilityID, v.PkgName, v.InstalledVersion)
		result = append(result, id)
	}
	slices.Sort(result)
	return result
}

type CmdErr struct {
	Err    error
	Stdout []byte
	Stderr []byte
	Output []byte
}

func (e *CmdErr) Error() string {
	return e.Err.Error()
}

var (
	ScanFixableOS = []string{"--pkg-types", "os", "--scanners", "vuln", "--ignore-unfixed"}
	ScanAllOS     = []string{"--pkg-types", "os", "--scanners", "vuln"}
)

// Scan runs a trivy scan of a image and returns back report.
func Scan(ctx context.Context, imageName string, scanType []string) (*Report, error) {
	flags := append([]string{"image"}, scanType...)
	flags = append(flags, "--format", "json", imageName)
	cmd, stdout, stderr := prepareCmd(
		ctx, "trivy", flags...,
	)
	err := cmd.Run()
	if err != nil {
		out := stderr.Bytes()
		if len(out) == 0 {
			out = stdout.Bytes()
		}
		return nil, &CmdErr{
			Err:    err,
			Stdout: stdout.Bytes(),
			Stderr: stderr.Bytes(),
			Output: out,
		}
	}

	return parseReport(stdout.Bytes())
}

func prepareCmd(ctx context.Context, name string, args ...string) (*exec.Cmd, *bytes.Buffer, *bytes.Buffer) {
	cmd := exec.CommandContext(ctx, name, args...)

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	return cmd, stdout, stderr
}
