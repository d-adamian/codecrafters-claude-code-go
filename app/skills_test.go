package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const skillText = `---
	name: apple
	description: Deploys the apple service to production.
	context: fork
	---

	Run the deploy script and report the version that was deployed.
`

func writeTestSkill(t *testing.T, tmpDir string) string {

	filePath := filepath.Join(tmpDir, "test-skill.md")
	content := skillText
	if err := os.WriteFile(filePath, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	return filePath
}

func TestParseSkill(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := writeTestSkill(t, tmpDir)
	skill, err := parseSkill(filePath)
	if err != nil {
		t.Fatalf("failed to parse skill: %v", err)
	}

	expectedName := "apple"
	if skill.Name != expectedName {
		t.Errorf("skill name: got=%v, want=%v", skill.Name, expectedName)
	}

	expectedDescription := "Deploys the apple service to production."
	if skill.Description != expectedDescription {
		t.Errorf("skill description: got=%v, want=%v", skill.Description, expectedDescription)
	}

	expectedContent := "Run the deploy script and report the version that was deployed."
	trimmedContent := strings.TrimSpace(skill.Content)
	if trimmedContent != expectedContent {
		t.Errorf("skill content: got=%v, want=%v", trimmedContent, expectedContent)
	}

	if skill.HasScripts {
		t.Errorf("skill has scripts: got=%v, want=%v", skill.HasScripts, false)
	}

	if !skill.ForkContext {
		t.Errorf("skill does not fork context: got=%v, want=%v", skill.ForkContext, true)
	}
}

func TestHasScripts(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := writeTestSkill(t, tmpDir)

	scriptsDir := filepath.Join(tmpDir, "scripts")
	err := os.Mkdir(scriptsDir, 0700)
	if err != nil {
		t.Fatalf("failed to create scripts dir: %v", err)
	}
	scriptPath := filepath.Join(scriptsDir, "deploy.sh")
	err = os.WriteFile(scriptPath, []byte("echo 'deploying'"), 0600)
	if err != nil {
		t.Fatalf("failed to write script: %v", err)
	}

	skill, err := parseSkill(filePath)
	if err != nil {
		t.Fatalf("failed to parse skill: %v", err)
	}

	if !skill.HasScripts {
		t.Errorf("skill has no scripts: got=%v, want=%v", skill.HasScripts, true)
	}
}

func TestTransformPrompt(t *testing.T) {
	appleSkill := Skill{
		Name:        "apple",
		Description: "Deploys the apple service to production.",
		Content:     "Run the deploy script and report the version that was deployed.",
	}

	skillWithArgument := Skill{
		Name:        "args",
		Description: "Test argument substitution.",
		Content:     "Positional args: 0 - $0, 1 - $1, 2 - $2. Full args: $ARGUMENTS",
	}

	secondSkillWithArgument := Skill{
		Name:        "args-2",
		Description: "Test argument substitution second skill",
		Content:     "Positional args for 2nd skill: 0 - $0, 1 - $1, 2 - $2. Full args: $ARGUMENTS",
	}

	skillWithScripts := Skill{
		Name:        "apple",
		Description: "Reports the checksum of the project data file.",
		Content:     "Run `scripts/checksum.sh` using the Bash tool.\n\nRespond with only the value it prints, and nothing else.",
		HasScripts:  true,
	}

	testCases := []struct {
		skills   []Skill
		prompt   string
		expected []string
	}{
		{
			skills:   []Skill{appleSkill},
			prompt:   "/apple",
			expected: []string{"Run the deploy script and report the version that was deployed."},
		},
		{
			skills:   []Skill{},
			prompt:   "/apple",
			expected: []string{"/apple"},
		},
		{
			skills:   []Skill{appleSkill},
			prompt:   "/banana",
			expected: []string{"/banana"},
		},
		{
			skills:   []Skill{appleSkill},
			prompt:   "apple",
			expected: []string{"apple"},
		},
		{
			skills:   []Skill{skillWithArgument},
			prompt:   "/args 1 2",
			expected: []string{"Positional args: 0 - 1, 1 - 2, 2 - . Full args: 1 2"},
		},
		{
			skills: []Skill{skillWithArgument, secondSkillWithArgument},
			prompt: "/args /args-2 1 2",
			expected: []string{
				"Positional args: 0 - 1, 1 - 2, 2 - . Full args: 1 2",
				"Positional args for 2nd skill: 0 - 1, 1 - 2, 2 - . Full args: 1 2",
			},
		},
		{
			skills: []Skill{skillWithScripts},
			prompt: "/apple",
			expected: []string{"Skill: apple (located at .claude/skills/apple)\n" +
				"Paths in the instructions below are relative to that folder.\n\n" +
				"Run `scripts/checksum.sh` using the Bash tool.\n\n" +
				"Respond with only the value it prints, and nothing else."},
		},
	}

	for _, tc := range testCases {
		result := TransformPrompt(tc.skills, tc.prompt)
		if !slices.Equal(result, tc.expected) {
			t.Errorf("transformPrompt(%v, %v): got=%v, want=%v", tc.skills, tc.prompt, result, tc.expected)
		}
	}
}
