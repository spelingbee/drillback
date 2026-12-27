package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestFlagErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{
			"global log level before the command",
			[]string{"--log-level", "dbug", "check"},
			`--log-level "dbug": expected trace, debug, info, warn or error`,
		},
		{
			"global log level after a subcommand",
			[]string{"recipe", "show", "gitea", "--log-level", "shout"},
			`--log-level "shout": expected trace, debug, info, warn or error`,
		},
		{
			"duplicate input",
			[]string{"recipe", "show", "gitea", "--input", "data=/a", "--input", "data=/b"},
			"--input data: given twice",
		},
		{
			"duplicate variable before loading the recipe",
			[]string{"check", "--recipe", "missing", "--set", "port=1", "--set", "port=2"},
			"--set port: given twice",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newRoot()
			var out bytes.Buffer
			root.SetOut(&out)
			root.SetArgs(tc.args)
			err := root.Execute()
			var ee *exitError
			if !errors.As(err, &ee) || ee.code != ExitError || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want exit 2 with %q", err, tc.want)
			}
			if out.Len() != 0 {
				t.Errorf("unexpected output on stdout: %s", out.String())
			}
		})
	}
}

func TestCheckHelpExplainsKeepPrecedence(t *testing.T) {
	root := newRoot()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"check", "--help"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "ignored if --keep is given") {
		t.Error("check --help does not say that --keep takes precedence over --keep-on-fail")
	}
}

func TestRecipeShowAcceptsDistinctOverrides(t *testing.T) {
	root := newRoot()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs([]string{"recipe", "show", "gitea", "--json", "--log-level", "trace",
		"--set", "db_name=one=two", "--set", "db_user=local",
		"--input", "data=/backup/data", "--input", "db=/backup/db"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	var got shownRecipe
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Vars["db_name"] != "one=two" || got.Vars["db_user"] != "local" {
		t.Error("recipe show did not preserve both variable values")
	}
	if len(got.Inputs) != 2 || got.Inputs[0].BackupPath != "/backup/data" || got.Inputs[1].BackupPath != "/backup/db" {
		t.Errorf("unexpected inputs: %+v", got.Inputs)
	}
}
