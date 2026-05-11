package main

import (
	"strings"
	"testing"
)

type testEnv struct {
	stdout, stderr strings.Builder
}

func TestRunValid(t *testing.T) {

	tests := []struct {
		name    string
		args    []string
		wantMsg string
	}{
		{
			name:    "default",
			args:    []string{},
			wantMsg: "addr=localhost:8080 read-timeout=1s idle-timeout=5s",
		},
		{
			name:    "withFlags",
			args:    []string{"-addr=localhost:8100", "-timeout.read=2s", "-timeout.idle=3s"},
			wantMsg: "addr=localhost:8100 read-timeout=2s idle-timeout=3s",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			// prepare the env for testing
			testenv := testEnv{}
			e := &env{
				stdout:   &testenv.stdout,
				stderr:   &testenv.stderr,
				args:     tt.args,
				testMode: true,
			}
			// run the program
			err := run(e)
			if err != nil {
				t.Errorf("got error: %v; want no error", err)
			}

			// check the outputs using test env variables
			if testenv.stdout.Len() > 0 {
				t.Errorf("got message on stdout: %v; want no message", testenv.stdout.String())
			}

			// check the log message on stderr
			log := testenv.stderr.String()
			if !strings.Contains(log, tt.wantMsg) {
				t.Errorf("got log: %v; want log contains: %v", log, tt.wantMsg)
			}
		})
	}
}
