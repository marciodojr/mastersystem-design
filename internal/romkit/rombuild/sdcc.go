package rombuild

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var sdccVersion = regexp.MustCompile(`\b4\.5\.0[[:space:]]+#\d+`)

const stackBottom = 0xd000

func findAssembler() (string, error) {
	version, err := exec.Command("sdcc", "--version").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("SDCC 4.5.0 is required on PATH: %w\n%s", err, version)
	}
	if !sdccVersion.Match(version) {
		return "", fmt.Errorf("expected SDCC 4.5.0, got %s", bytes.TrimSpace(version))
	}
	searchDirs, err := exec.Command("sdcc", "-mz80", "--print-search-dirs").Output()
	if err != nil {
		return "", fmt.Errorf("locate SDCC assembler: %w", err)
	}
	// SDCC reports its own search path first. Use its matching assembler.
	programs, ok := strings.CutPrefix(string(searchDirs), "programs:\n")
	if !ok {
		return "", fmt.Errorf("SDCC did not report its program directory")
	}
	bin, _, _ := strings.Cut(programs, "\n")
	assemblerPath := filepath.Join(strings.TrimSpace(bin), "sdasz80")
	if !filepath.IsAbs(assemblerPath) {
		return "", fmt.Errorf("SDCC did not report an absolute program directory")
	}
	return assemblerPath, nil
}

func compileAndLink(work, assemblerPath string, sources []string) error {
	link := []string{"-mz80", "--no-std-crt0", "--code-loc", "0x0100",
		"--data-loc", "0xc000", "-o", "game.ihx"}
	for index, source := range sources {
		var err error
		object := fmt.Sprintf("source-%d.rel", index)
		if filepath.Ext(source) == ".c" {
			err = run(work, "sdcc", "-mz80", "-I", work, "-c", "-o", object, source)
		} else {
			err = run(work, assemblerPath, "-I"+filepath.Dir(source), "-o", object, source)
		}
		if err != nil {
			return err
		}
		link = append(link, object)
	}
	if err := run(work, "sdcc", link...); err != nil {
		return err
	}
	return checkRAM(filepath.Join(work, "game.map"))
}

func run(dir, command string, args ...string) error {
	cmd := exec.Command(command, args...)
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s %s: %w\n%s", filepath.Base(command), strings.Join(args, " "), err, output)
	}
	return nil
}

var ramArea = regexp.MustCompile(`(?m)^(_DATA|_INITIALIZED|_BSEG|_BSS|_HEAP)[ \t]+([0-9A-Fa-f]+)[ \t]+([0-9A-Fa-f]+)`)

func checkRAM(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	for _, match := range ramArea.FindAllSubmatch(data, -1) {
		var start, size uint64
		if _, err := fmt.Sscanf(string(match[2])+" "+string(match[3]), "%x %x", &start, &size); err != nil {
			return err
		}
		if size != 0 && (start < 0xc000 || start >= stackBottom || size > stackBottom-start) {
			return fmt.Errorf("linker area %s exceeds the $C000–$CFFF static RAM range", match[1])
		}
	}
	return nil
}
