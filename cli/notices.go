package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"aether/internal/blueprint"
	"aether/internal/theme"
)

// planThemeOutput is replaced by tests.
var planThemeOutput = theme.PlanThemeOutput

// applyThemeName is the Omarchy theme folder that a plain apply writes.
const applyThemeName = "aether"

// printPlanNotices says on stderr what a write is going to ignore or leave out.
// Call it before the write. gone adds files the caller already knows are gone.
func printPlanNotices(state *theme.ThemeState, settings theme.Settings, name string, export bool, gone ...string) {
	printLines(PlanNotices(state, settings, name, export, gone...))
}

func printLines(lines []string) {
	for _, line := range lines {
		fmt.Fprintln(os.Stderr, line)
	}
}

// PlanNotices is what printPlanNotices says, one sentence a line.
func PlanNotices(state *theme.ThemeState, settings theme.Settings, name string, export bool, gone ...string) []string {
	var lines []string
	plan, err := planThemeOutput(state, settings, name, export)
	if err != nil {
		// Only a theme.toml has settings that could be lost without a word.
		if state.Source != nil {
			lines = append(lines, fmt.Sprintf("Warning: could not check what this write leaves out: %v", err))
		}
		plan = theme.OutputPlan{}
		// The plan names these itself, and knows which a save keeps.
		if state.Source != nil {
			plan.LeftOut = slices.Clone(state.Source.LeftOut)
			plan.LinksLeftOut = slices.Clone(state.Source.LinksLeftOut)
		}
	}
	for _, path := range gone {
		if !slices.Contains(plan.Missing, path) {
			plan.Missing = append(plan.Missing, path)
		}
	}
	var out bytes.Buffer
	writePlanNotices(&out, plan)
	if text := strings.TrimSuffix(out.String(), "\n"); text != "" {
		lines = append(lines, strings.Split(text, "\n")...)
	}
	return lines
}

// ResultNotices is what only the write itself found out.
func ResultNotices(result *theme.ApplyResult) []string {
	if result == nil || result.Reason != theme.ReasonCheckFailed {
		return nil
	}
	return []string{checkFailedNotice}
}

const checkFailedNotice = "Omarchy could not read the theme.toml, so colors.toml is written."

// GoneNotice names files that are gone.
func GoneNotice(paths []string) string {
	return "These files are gone: " + plainNames(paths) + "."
}

func writePlanNotices(w io.Writer, plan theme.OutputPlan) {
	list := func(format string, names []string) {
		if len(names) > 0 {
			fmt.Fprintf(w, format+"\n", plainNames(names))
		}
	}
	// The other reasons for colors.toml lose nothing.
	if plan.Reason == theme.ReasonCheckFailed {
		fmt.Fprintln(w, checkFailedNotice)
	}
	list("Omarchy will ignore these app colors: %s.", plan.IgnoredPicks)
	if plan.LookOnly && len(plan.IgnoredPicks) > 0 {
		fmt.Fprintln(w, "Only the window settings are the reason. Without them the app colors work.")
	}
	list("Your Omarchy can't use these settings, so they are left out: %s.", plan.LookLeftOut)
	list("A copy leaves out: %s.", plan.LeftOut)
	list("Links that point outside the theme are left out: %s.", plan.LinksLeftOut)
	if plan.DroppedPalette != "" {
		fmt.Fprintf(w, "Your Omarchy can't use a second palette, so the %s palette is left out.\n", plan.DroppedPalette)
	}
	if len(plan.Missing) > 0 {
		fmt.Fprintln(w, GoneNotice(plan.Missing))
	}
	if plan.NeedsNewer {
		fmt.Fprintln(w, "The other settings in theme.toml need a newer Omarchy.")
	}
	if plan.Folder == theme.FolderReplacesSettings {
		fmt.Fprintln(w, "The theme.toml in this folder is not the one being written. Its settings will be replaced.")
	}
}

// plainNames joins names from a file or a link, without their control codes.
func plainNames(names []string) string {
	plain := make([]string, len(names))
	for i, name := range names {
		if strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) {
			name = strconv.Quote(name)
		}
		plain[i] = name
	}
	return strings.Join(plain, ", ")
}

// printBlueprintNotices says what loading a blueprint left out.
func printBlueprintNotices(bp *blueprint.Blueprint) {
	printLines(BlueprintNotices(bp))
}

// BlueprintNotices is what printBlueprintNotices says.
func BlueprintNotices(bp *blueprint.Blueprint) []string {
	var lines []string
	if len(bp.LookLeftOut) > 0 {
		lines = append(lines, "Bad window settings left out: "+plainNames(bp.LookLeftOut)+".")
	}
	if bp.SourceDamaged {
		lines = append(lines, "The theme.toml is damaged, so it is left out.")
	}
	return lines
}

// printColorsOnly says that a theme.toml import took the palette alone (C14).
func printColorsOnly(bp *blueprint.Blueprint) {
	if bp.FromThemeToml {
		fmt.Fprintf(os.Stderr, "Imported the colors only from theme.toml (%s palette).\n", bp.Palette.Mode)
	}
}
