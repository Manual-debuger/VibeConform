package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// gateWorkflows are the workflows gate 1 needs green on the candidate's
// commit: Contract, whose job "Contract / audit" is the required check,
// and Examples.
var gateWorkflows = []string{"Contract", "Examples"}

// workflowRun is a workflow run as gh run list --json reports it.
type workflowRun struct {
	WorkflowName string `json:"workflowName"`
	Status       string `json:"status"`
	Conclusion   string `json:"conclusion"`
}

// checkCI reads through gh whether the gate's workflows passed on sha.
// Without gh, or when gh cannot reach GitHub, the answer is unverified,
// not failed: the check still runs offline.
func (e env) checkCI(sha string) (status, string) {
	gh, ok := e.lookPath("gh")
	if !ok {
		return unverified, "gh is not on PATH; check Contract and Examples on " + shortSHA(sha) + " by hand"
	}
	cmd := exec.Command(gh, "run", "list", "--commit", sha, "--json", "workflowName,status,conclusion", "--limit", "100") // #nosec G204 G702 -- gh from PATH, with the commit this command read from git
	cmd.Dir, cmd.Env = e.dir, e.environ
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg, _, _ := strings.Cut(strings.TrimSpace(stderr.String()), "\n")
		return unverified, fmt.Sprintf("gh could not read the runs of %s (%v): %s", shortSHA(sha), err, msg)
	}
	var runs []workflowRun
	if err := json.Unmarshal(out, &runs); err != nil {
		return unverified, fmt.Sprintf("gh's answer is not the expected JSON: %v", err)
	}
	return judgeRuns(runs, sha)
}

// judgeRuns reads the newest run of each gate workflow; gh lists the
// newest first. A cancelled run has no result: the workflows cancel a
// run of main when a newer push to main starts one, so it is unverified,
// not failed.
func judgeRuns(runs []workflowRun, sha string) (status, string) {
	var failed, pending, missing []string
	for _, name := range gateWorkflows {
		i := indexRun(runs, name)
		switch {
		case i < 0:
			missing = append(missing, name)
		case runs[i].Status != "completed" || runs[i].Conclusion == "cancelled":
			pending = append(pending, fmt.Sprintf("%s (%s)", name, runs[i].Status+" "+runs[i].Conclusion))
		case runs[i].Conclusion != "success":
			failed = append(failed, fmt.Sprintf("%s (%s)", name, runs[i].Conclusion))
		}
	}
	at := " on " + shortSHA(sha)
	switch {
	case len(failed) > 0 || len(missing) > 0:
		var parts []string
		if len(failed) > 0 {
			parts = append(parts, "failed: "+strings.Join(failed, ", "))
		}
		if len(missing) > 0 {
			parts = append(parts, "no run: "+strings.Join(missing, ", "))
		}
		return fail, strings.Join(parts, "; ") + at
	case len(pending) > 0:
		return unverified, "no result yet: " + strings.Join(pending, ", ") + at + "; rerun or wait, then check again"
	}
	return pass, strings.Join(gateWorkflows, " and ") + " passed" + at
}

func indexRun(runs []workflowRun, name string) int {
	for i, r := range runs {
		if r.WorkflowName == name {
			return i
		}
	}
	return -1
}
