package programstore

import "os"
import "testing"

func TestInstallAndRead(t *testing.T) {

	playground := t.TempDir()

	program, err0 := Install(playground, "jwt-tool", "./work/tools/jwt/main.go", "sourcehash", []byte("binary-v1"), false)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	if program.Name != "jwt-tool" {
		t.Errorf("Expected jwt-tool, got %q", program.Name)
	}

	programs, err1 := Read(playground)

	if err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	if len(programs) != 1 {
		t.Fatalf("Expected one program, got %d", len(programs))
	}

	if Find(programs, "jwt-tool") == nil {
		t.Errorf("Expected to find jwt-tool")
	}

	if Map(programs)["jwt-tool"] != program.BinaryPath {
		t.Errorf("Expected mapped binary path")
	}

	if err2 := Verify(program); err2 != nil {
		t.Errorf("Expected %v to be nil", err2)
	}

}

func TestInstallRejectsOverwrite(t *testing.T) {

	playground := t.TempDir()

	if _, err0 := Install(playground, "jwt-tool", "./work/tools/jwt/main.go", "sourcehash", []byte("binary-v1"), false); err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	_, err1 := Install(playground, "jwt-tool", "./work/tools/jwt/main.go", "sourcehash", []byte("binary-v2"), false)

	if err1 == nil {
		t.Fatal("Expected an overwrite error")
	}

	program, err2 := Install(playground, "jwt-tool", "./work/tools/jwt/main.go", "sourcehash", []byte("binary-v2"), true)

	if err2 != nil {
		t.Fatalf("Expected %v to be nil", err2)
	}

	if err3 := Verify(program); err3 != nil {
		t.Errorf("Expected %v to be nil", err3)
	}

}

func TestVerifyDetectsTamper(t *testing.T) {

	playground := t.TempDir()
	program, err0 := Install(playground, "jwt-tool", "./work/tools/jwt/main.go", "sourcehash", []byte("binary-v1"), false)

	if err0 != nil {
		t.Fatalf("Expected %v to be nil", err0)
	}

	if err1 := os.WriteFile(program.BinaryPath, []byte("tampered"), 0755); err1 != nil {
		t.Fatalf("Expected %v to be nil", err1)
	}

	if err2 := Verify(program); err2 == nil {
		t.Fatal("Expected an integrity error")
	}

}

func TestIsValidName(t *testing.T) {

	for _, name := range []string{"jwt-tool", "auth_tool", "xss2"} {

		if IsValidName(name) == false {
			t.Errorf("Expected %q to be valid", name)
		}

	}

	for _, name := range []string{"", "JWT", "1tool", "tool/name", "tool name"} {

		if IsValidName(name) == true {
			t.Errorf("Expected %q to be invalid", name)
		}

	}

}
