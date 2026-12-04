package console

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestNewCommand(t *testing.T) {
	var got []string
	command := New("greet", func(ctx context.Context, args []string) error {
		got = append([]string(nil), args...)
		return nil
	})
	if command.Name() != "greet" {
		t.Fatalf("Name = %q", command.Name())
	}
	if err := command.Run(context.Background(), []string{"dünya", "bracket"}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !reflect.DeepEqual(got, []string{"dünya", "bracket"}) {
		t.Fatalf("args = %#v", got)
	}
}

func TestRunDispatches(t *testing.T) {
	var got []string
	commands := []Command{
		New("greet", func(ctx context.Context, args []string) error {
			got = append([]string(nil), args...)
			return nil
		}),
		New("other", func(ctx context.Context, args []string) error {
			t.Fatal("wrong command executed")
			return nil
		}),
	}
	if err := Run(context.Background(), commands, []string{"greet", "ada"}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !reflect.DeepEqual(got, []string{"ada"}) {
		t.Fatalf("args = %#v", got)
	}
}

func TestRunNoCommand(t *testing.T) {
	if err := Run(context.Background(), nil, nil); !errors.Is(err, ErrNoCommand) {
		t.Fatalf("error = %v, want ErrNoCommand", err)
	}
}

func TestRunUnknownCommand(t *testing.T) {
	commands := []Command{
		New("zeta", func(context.Context, []string) error { return nil }),
		New("alpha", func(context.Context, []string) error { return nil }),
	}
	err := Run(context.Background(), commands, []string{"missing"})
	var unknown *UnknownCommandError
	if !errors.As(err, &unknown) {
		t.Fatalf("error = %v, want UnknownCommandError", err)
	}
	if unknown.Name != "missing" {
		t.Fatalf("Name = %q", unknown.Name)
	}
	if !reflect.DeepEqual(unknown.Available, []string{"alpha", "zeta"}) {
		t.Fatalf("Available = %#v", unknown.Available)
	}
	if !strings.Contains(err.Error(), "alpha, zeta") {
		t.Fatalf("error = %q", err)
	}
}

func TestHandlerErrorPropagates(t *testing.T) {
	want := errors.New("boom")
	command := New("fail", func(context.Context, []string) error { return want })
	if err := Run(context.Background(), []Command{command}, []string{"fail"}); !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
}

func TestLookupAndNames(t *testing.T) {
	alpha := New("alpha", func(context.Context, []string) error { return nil })
	zeta := New("zeta", func(context.Context, []string) error { return nil })
	commands := []Command{zeta, nil, alpha}

	if got, ok := Lookup(commands, "alpha"); !ok || got.Name() != alpha.Name() {
		t.Fatalf("Lookup = %v, %v", got, ok)
	}
	if _, ok := Lookup(commands, "missing"); ok {
		t.Fatal("Lookup found a missing command")
	}
	if got := Names(commands); !reflect.DeepEqual(got, []string{"alpha", "zeta"}) {
		t.Fatalf("Names = %#v", got)
	}
}
