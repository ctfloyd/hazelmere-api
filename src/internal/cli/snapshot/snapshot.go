package snapshot

import (
	"errors"
	"flag"
	"fmt"
	"slices"
	"strings"

	"github.com/ctfloyd/hazelmere-api/src/internal/cli/clientcfg"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
)

func RunSetSkill(env string, configPath string, args []string) error {
	flags := flag.NewFlagSet("snapshot set-skill", flag.ContinueOnError)
	cfg := clientcfg.Register(flags, env, configPath)
	id := flags.String("id", "", "snapshot id")
	skill := flags.String("skill", "", "activity type, e.g. ATTACK")
	level := flags.Int("level", 0, "skill level")
	xp := flags.Int("xp", 0, "skill experience")
	apply := flags.Bool("apply", false, "write the change; without it the command only reports what it would do")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if strings.TrimSpace(*id) == "" {
		return errors.New("-id is required")
	}

	activityType, err := validateSkill(*skill)
	if err != nil {
		return err
	}

	request := api.UpdateSnapshotSkillRequest{}
	changed := false
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "level":
			request.Level = level
			changed = true
		case "xp":
			request.Experience = xp
			changed = true
		}
	})

	if !changed {
		return errors.New("no fields supplied; pass at least one of -level, -xp")
	}

	fmt.Printf("snapshot %s skill %s -> %s\n", *id, activityType, describeSkillUpdate(request))

	hz, err := cfg.Client()
	if err != nil {
		return err
	}

	if !*apply {
		fmt.Println("Dry run; re-run with -apply to write.")
		return nil
	}

	updated, err := hz.Snapshot.UpdateSkill(*id, activityType, request)
	if err != nil {
		return err
	}

	fmt.Printf("Updated snapshot %s\n", updated.Snapshot.Id)
	return nil
}

func RunDelete(env string, configPath string, args []string) error {
	flags := flag.NewFlagSet("snapshot delete", flag.ContinueOnError)
	cfg := clientcfg.Register(flags, env, configPath)
	id := flags.String("id", "", "snapshot id")
	apply := flags.Bool("apply", false, "write the change; without it the command only reports what it would do")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if strings.TrimSpace(*id) == "" {
		return errors.New("-id is required")
	}

	hz, err := cfg.Client()
	if err != nil {
		return err
	}

	fmt.Printf("Would delete snapshot %s\n", *id)

	if !*apply {
		fmt.Println("Re-run with -apply to delete.")
		return nil
	}

	deleted, err := hz.Snapshot.DeleteSnapshot(*id)
	if err != nil {
		return err
	}

	fmt.Printf("Deleted snapshot %s (user %s)\n", deleted.Snapshot.Id, deleted.Snapshot.UserId)
	return nil
}

func validateSkill(raw string) (api.ActivityType, error) {
	trimmed := strings.ToUpper(strings.TrimSpace(raw))
	if trimmed == "" {
		return "", errors.New("-skill is required")
	}

	activityType := api.ActivityType(trimmed)
	if !slices.Contains(api.AllSkillActivityTypes, activityType) {
		names := make([]string, len(api.AllSkillActivityTypes))
		for i, at := range api.AllSkillActivityTypes {
			names[i] = string(at)
		}
		return "", fmt.Errorf("%q is not a valid skill activity type; valid values: %s", raw, strings.Join(names, ", "))
	}

	return activityType, nil
}

func describeSkillUpdate(request api.UpdateSnapshotSkillRequest) string {
	var parts []string
	if request.Level != nil {
		parts = append(parts, fmt.Sprintf("level=%d", *request.Level))
	}
	if request.Experience != nil {
		parts = append(parts, fmt.Sprintf("experience=%d", *request.Experience))
	}
	return strings.Join(parts, " ")
}
