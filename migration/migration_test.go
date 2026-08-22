package migration

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
)

func TestRunRejectsUnsupportedDirection(t *testing.T) {
	err := Run(context.Background(), Direction("status"), Options{}, nil)
	if err == nil || !strings.Contains(err.Error(), `unsupported direction "status"`) {
		t.Fatalf("Run() error = %v", err)
	}
}

func TestRunFailures(t *testing.T) {
	openErr := errors.New("open failed")
	runErr := errors.New("run failed")
	closeErr := errors.New("close failed")

	tests := []struct {
		name      string
		openErr   error
		runErr    error
		closeErr  error
		want      []string
		wantRun   bool
		wantClose bool
	}{
		{name: "open", openErr: openErr, want: []string{"open postgres database", "open failed"}},
		{name: "execute", runErr: runErr, want: []string{"run up", "run failed"}, wantRun: true, wantClose: true},
		{name: "close", closeErr: closeErr, want: []string{"close database", "close failed"}, wantRun: true, wantClose: true},
		{name: "execute and close", runErr: runErr, closeErr: closeErr, want: []string{"run failed", "close failed"}, wantRun: true, wantClose: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ran, closed bool
			deps := dependencies{
				open: func(driver, source string) (*sql.DB, error) {
					if driver != "postgres" || source != "dsn" {
						t.Fatalf("open(%q, %q)", driver, source)
					}
					return &sql.DB{}, tt.openErr
				},
				run: func(ctx context.Context, command string, db *sql.DB, dir string, args ...string) error {
					ran = true
					if command != "up" || dir != "migrations" {
						t.Fatalf("run command=%q dir=%q", command, dir)
					}
					return tt.runErr
				},
				close: func(*sql.DB) error {
					closed = true
					return tt.closeErr
				},
			}
			logger := slog.New(slog.NewTextHandler(io.Discard, nil))
			err := run(context.Background(), Up, Options{Driver: "postgres", Source: "dsn", Directory: "migrations"}, logger, deps)
			for _, want := range tt.want {
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Fatalf("run() error = %v, want substring %q", err, want)
				}
			}
			if ran != tt.wantRun || closed != tt.wantClose {
				t.Fatalf("ran=%v closed=%v, want ran=%v closed=%v", ran, closed, tt.wantRun, tt.wantClose)
			}
		})
	}
}

func TestRunSuccessUsesDefaults(t *testing.T) {
	var command, dir string
	deps := dependencies{
		open: func(string, string) (*sql.DB, error) { return &sql.DB{}, nil },
		run: func(_ context.Context, gotCommand string, _ *sql.DB, gotDir string, _ ...string) error {
			command, dir = gotCommand, gotDir
			return nil
		},
		close: func(*sql.DB) error { return nil },
	}
	if err := run(context.Background(), Down, Options{}, nil, deps); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if command != "down" || dir != "./db/migration" {
		t.Fatalf("command=%q dir=%q", command, dir)
	}
}
