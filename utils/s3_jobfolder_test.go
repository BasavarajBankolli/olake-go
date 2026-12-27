package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestS3LocalPathIsPerJob(t *testing.T) {
	cases := []struct{ key, want string }{
		{"job1/source.json", filepath.Join("olake-s3", "job", "job1")},
		{"job2/source.json", filepath.Join("olake-s3", "job", "job2")},
		{"source.json", filepath.Join("olake-s3", "job")},
		{"../../x/source.json", filepath.Join("olake-s3", "job", "x")},
	}
	for _, c := range cases {
		if got := s3LocalPath("job", c.key); got != c.want {
			t.Errorf("s3LocalPath(%q) = %q, want %q", c.key, got, c.want)
		}
	}
}

func TestRemoveOldOutputs(t *testing.T) {
	t.Chdir(t.TempDir()) // work in a throwaway folder

	oldState := filepath.Join("olake-s3", "job", "job1", "state.json")
	config := filepath.Join("olake-s3", "job", "job1", "source.json")
	otherState := filepath.Join("olake-s3", "job", "job2", "state.json")
	for _, file := range []string{oldState, config, otherState} {
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	flag := "s3://job/job1/source.json"
	if err := removeOldOutputs([]*string{&flag}); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(oldState); !os.IsNotExist(err) {
		t.Error("old state.json of job1 should be deleted")
	}
	for _, file := range []string{config, otherState} {
		if _, err := os.Stat(file); err != nil {
			t.Errorf("%s should still exist: %v", file, err)
		}
	}
}
