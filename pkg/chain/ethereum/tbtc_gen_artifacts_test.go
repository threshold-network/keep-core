package ethereum

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// tbtcGenEnvironments are the npm tags the tbtc bindings are generated from:
// `development` for PR CI images, `sepolia` and `mainnet` for testnet and
// release builds.
var tbtcGenEnvironments = []string{"development", "sepolia", "mainnet"}

// TestTbtcGenPreparesArtifactsWithoutReservationSurface runs the tbtc binding
// generator's artifact preparation against packages shaped like the published
// ones: none carries ReservationRouter.json or ReservationVault.json, and
// their Bridge and WalletProposalValidator artifacts lack the reservation
// methods the client binds against.
//
// The assertion that fails on the old code: the vendored fallbacks and the
// method patch applied to `development` only, so preparation stopped on the
// missing ReservationRouter.json for `sepolia` and `mainnet`, and no testnet
// or release image could be built.
func TestTbtcGenPreparesArtifactsWithoutReservationSurface(t *testing.T) {
	genDir := tbtcGenDir(t)

	for _, environment := range tbtcGenEnvironments {
		t.Run(environment, func(t *testing.T) {
			artifacts := t.TempDir()
			writeTbtcGenArtifact(t, artifacts, "Bridge.json", `{
  "address": "0x0000000000000000000000000000000000000001",
  "abi": [{"type": "function", "name": "depositParameters", "inputs": [], "outputs": [], "stateMutability": "view"}]
}`)
			writeTbtcGenArtifact(t, artifacts, "WalletProposalValidator.json", `{
  "address": "0x0000000000000000000000000000000000000002",
  "abi": [{"type": "function", "name": "validateDepositSweepProposal", "inputs": [], "outputs": [], "stateMutability": "view"}]
}`)

			prepareTbtcGenArtifacts(t, genDir, environment, artifacts)

			for _, name := range []string{"ReservationRouter", "ReservationVault"} {
				got := readTbtcGenFile(t, filepath.Join(artifacts, name+".json"))
				want := readTbtcGenFile(t, filepath.Join(genDir, name+".fallback-artifact.json"))
				if !bytes.Equal(got, want) {
					t.Errorf("%s.json is not the vendored fallback artifact", name)
				}
			}

			bridge := tbtcGenABIEntries(t, filepath.Join(artifacts, "Bridge.json"))
			isReserved, ok := bridge["isReservedDeposit"]
			if !ok {
				t.Fatal("Bridge.json was not patched with isReservedDeposit")
			}
			if len(isReserved.Inputs) != 1 || isReserved.Inputs[0].Type != "uint256" ||
				len(isReserved.Outputs) != 1 || isReserved.Outputs[0].Type != "bool" {
				t.Errorf("unexpected isReservedDeposit shape: %+v", isReserved)
			}
			if _, ok := bridge["depositParameters"]; !ok {
				t.Error("the published Bridge methods were not kept")
			}

			validator := tbtcGenABIEntries(t, filepath.Join(artifacts, "WalletProposalValidator.json"))
			for _, method := range []string{
				"validateReservationAnchorProposal",
				"validateReservationReanchorProposal",
			} {
				if _, ok := validator[method]; !ok {
					t.Errorf("WalletProposalValidator.json was not patched with %s", method)
				}
			}
			if _, ok := validator["validateDepositSweepProposal"]; !ok {
				t.Error("the published WalletProposalValidator methods were not kept")
			}
		})
	}
}

// TestTbtcGenKeepsPublishedReservationArtifacts pins that preparation leaves a
// package alone once it publishes the reservation artifacts and methods: the
// fallbacks and the patch apply only to what is missing, in every environment.
func TestTbtcGenKeepsPublishedReservationArtifacts(t *testing.T) {
	genDir := tbtcGenDir(t)

	published := map[string]string{
		"ReservationRouter.json": `{"address": "0x00000000000000000000000000000000000000a1", "abi": []}`,
		"ReservationVault.json":  `{"address": "0x00000000000000000000000000000000000000a2", "abi": []}`,
		"Bridge.json": `{"address": "0x00000000000000000000000000000000000000a3", "abi": [
  {"type": "function", "name": "isReservedDeposit", "inputs": [{"name": "depositKey", "type": "uint256"}], "outputs": [{"name": "", "type": "bool"}], "stateMutability": "view"}
]}`,
		"WalletProposalValidator.json": `{"address": "0x00000000000000000000000000000000000000a4", "abi": [
  {"type": "function", "name": "validateReservationAnchorProposal", "inputs": [{"name": "proposal", "type": "tuple", "components": [{"name": "requestNonce", "type": "uint64"}]}], "outputs": [], "stateMutability": "view"}
]}`,
	}

	for _, environment := range tbtcGenEnvironments {
		t.Run(environment, func(t *testing.T) {
			artifacts := t.TempDir()
			for name, content := range published {
				writeTbtcGenArtifact(t, artifacts, name, content)
			}

			prepareTbtcGenArtifacts(t, genDir, environment, artifacts)

			for name, content := range published {
				if got := readTbtcGenFile(t, filepath.Join(artifacts, name)); string(got) != content {
					t.Errorf("%s was changed although it was published", name)
				}
			}
		})
	}
}

// tbtcGenDir returns the absolute path of the tbtc binding generator, whose
// Makefile includes ../../common/gen/Makefile.
func tbtcGenDir(t *testing.T) string {
	t.Helper()

	for _, tool := range []string{"make", "jq"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Fatalf("the tbtc binding generator needs %s on PATH: [%v]", tool, err)
		}
	}

	dir, err := filepath.Abs(filepath.Join("tbtc", "gen"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "Makefile")); err != nil {
		t.Fatalf("tbtc binding generator not found at %s: [%v]", dir, err)
	}
	return dir
}

// prepareTbtcGenArtifacts runs the generator's artifact preparation - the
// two reservation artifact rules and patch-artifacts - against the artifacts
// in dir, pointing artifacts_dir at dir so nothing in the source tree changes.
func prepareTbtcGenArtifacts(t *testing.T, genDir, environment, dir string) {
	t.Helper()

	cmd := exec.Command(
		"make",
		"--no-print-directory",
		"-C", genDir,
		"environment="+environment,
		"artifacts_dir="+dir,
		filepath.Join(dir, "ReservationRouter.json"),
		filepath.Join(dir, "ReservationVault.json"),
		"patch-artifacts",
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf(
			"artifact preparation failed for environment %s: [%v]\n%s",
			environment,
			err,
			output,
		)
	}
}

func writeTbtcGenArtifact(t *testing.T, dir, name, content string) {
	t.Helper()

	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readTbtcGenFile(t *testing.T, path string) []byte {
	t.Helper()

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read %s: [%v]", path, err)
	}
	return content
}

// tbtcGenABIEntry is the part of an ABI entry the assertions look at.
type tbtcGenABIEntry struct {
	Name   string `json:"name"`
	Inputs []struct {
		Type string `json:"type"`
	} `json:"inputs"`
	Outputs []struct {
		Type string `json:"type"`
	} `json:"outputs"`
}

// tbtcGenABIEntries reads an artifact's ABI keyed by entry name.
func tbtcGenABIEntries(t *testing.T, path string) map[string]tbtcGenABIEntry {
	t.Helper()

	var artifact struct {
		ABI []tbtcGenABIEntry `json:"abi"`
	}
	if err := json.Unmarshal(readTbtcGenFile(t, path), &artifact); err != nil {
		t.Fatalf("cannot parse %s: [%v]", path, err)
	}

	entries := make(map[string]tbtcGenABIEntry, len(artifact.ABI))
	for _, entry := range artifact.ABI {
		entries[entry.Name] = entry
	}
	return entries
}
