package sol

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestShellEnvWithoutAliasesOrFunctions(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is required for shell environment inspection")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	rc := "unalias -a\nfor name in $(compgen -A function); do unset -f \"$name\"; done\n"
	if err := os.WriteFile(filepath.Join(home, ".bashrc"), []byte(rc), 0600); err != nil {
		t.Fatal(err)
	}
	env, err := getShellEnv()
	if err != nil {
		t.Fatal(err)
	}
	if len(env.AliasDefs) != 0 || len(env.FuncDefs) != 0 {
		t.Fatalf("unexpected definitions: aliases %v, functions %v", env.AliasDefs, env.FuncDefs)
	}
	if len(env.Builtins) == 0 {
		t.Fatal("expected bash builtins")
	}
}
