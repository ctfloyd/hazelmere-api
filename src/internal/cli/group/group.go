package group

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/ctfloyd/hazelmere-api/src/internal/cli/clientcfg"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-api/src/pkg/client"
)

func RunAdd(env string, configPath string, args []string) error {
	flags := flag.NewFlagSet("group add", flag.ContinueOnError)
	cfg := clientcfg.Register(flags, env, configPath)
	name := flags.String("name", "", "group name as it appears on the hiscores")
	size := flags.Int("size", 0, "group size (2-5)")
	mode := flags.String("mode", string(api.GroupGameModeGroupIronman), "GROUP_IRONMAN or HARDCORE_GROUP_IRONMAN")
	theme := flags.String("theme", "", "free-form theme, used to flavour celebration messages")
	channel := flags.String("channel", "", "discord channel id for this group's updates")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if strings.TrimSpace(*name) == "" || *size == 0 {
		return errors.New("both -name and -size are required")
	}

	hz, err := cfg.Client()
	if err != nil {
		return err
	}

	response, err := hz.Group.CreateGroup(api.CreateGroupRequest{
		Name:             *name,
		Size:             *size,
		GameMode:         api.GroupGameModeFromValue(*mode),
		Theme:            *theme,
		DiscordChannelId: *channel,
		TrackingStatus:   api.TrackingStatusEnabled,
	})
	if err != nil {
		return err
	}

	created := response.Group
	fmt.Printf("Tracking %s (size %d, %s)\n", created.Name, created.Size, created.GameMode)
	fmt.Printf("  id:      %s\n", created.Id)
	fmt.Printf("  channel: %s\n", created.DiscordChannelId)
	if created.Theme != "" {
		fmt.Printf("  theme:   %s\n", created.Theme)
	}

	return nil
}

func RunList(env string, configPath string, args []string) error {
	flags := flag.NewFlagSet("group list", flag.ContinueOnError)
	cfg := clientcfg.Register(flags, env, configPath)
	if err := flags.Parse(args); err != nil {
		return err
	}

	hz, err := cfg.Client()
	if err != nil {
		return err
	}

	response, err := hz.Group.GetAllGroups()
	if err != nil {
		return err
	}

	if len(response.Groups) == 0 {
		fmt.Println("No groups are tracked.")
		return nil
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "ID\tNAME\tSIZE\tMODE\tTRACKING\tRANK\tTHEME")

	for _, g := range response.Groups {
		fmt.Fprintf(writer, "%s\t%s\t%d\t%s\t%s\t%s\t%s\n",
			g.Id, g.Name, g.Size, g.GameMode, g.TrackingStatus, latestRank(hz, g.Id), g.Theme)
	}

	return writer.Flush()
}

func RunGoal(env string, configPath string, args []string) error {
	flags := flag.NewFlagSet("group goal", flag.ContinueOnError)
	cfg := clientcfg.Register(flags, env, configPath)
	groupName := flags.String("group", "", "tracked group name")
	positions := flags.String("position", "", "target position, or a comma-separated list to queue several")
	overtake := flags.String("overtake", "", "target another group by name")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if strings.TrimSpace(*groupName) == "" {
		return errors.New("-group is required")
	}
	if (*positions == "") == (*overtake == "") {
		return errors.New("give exactly one of -position or -overtake")
	}

	hz, err := cfg.Client()
	if err != nil {
		return err
	}

	target, err := FindGroupByName(hz, *groupName)
	if err != nil {
		return err
	}

	requests, err := goalRequests(*positions, *overtake)
	if err != nil {
		return err
	}

	for _, request := range requests {
		created, err := hz.GroupGoal.CreateGoal(target.Id, request)
		if err != nil {
			return err
		}
		fmt.Printf("Queued %q for %s at sequence %d\n", created.Goal.Describe(), target.Name, created.Goal.Sequence)
	}

	return nil
}

func RunGoals(env string, configPath string, args []string) error {
	flags := flag.NewFlagSet("group goals", flag.ContinueOnError)
	cfg := clientcfg.Register(flags, env, configPath)
	groupName := flags.String("group", "", "tracked group name")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if strings.TrimSpace(*groupName) == "" {
		return errors.New("-group is required")
	}

	hz, err := cfg.Client()
	if err != nil {
		return err
	}

	target, err := FindGroupByName(hz, *groupName)
	if err != nil {
		return err
	}

	response, err := hz.GroupGoal.GetGoalsForGroup(target.Id)
	if err != nil {
		return err
	}

	if len(response.Goals) == 0 {
		fmt.Printf("%s has no goals.\n", target.Name)
		return nil
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "SEQ\tSTATUS\tTARGET\tSTART\tACHIEVED")
	for _, goal := range response.Goals {
		fmt.Fprintf(writer, "%d\t%s\t%s\t%s\t%s\n",
			goal.Sequence, goal.Status, goal.Describe(), rankOrDash(goal.StartRank), rankOrDash(goal.AchievedRank))
	}

	return writer.Flush()
}

func goalRequests(positions string, overtake string) ([]api.CreateGroupGoalRequest, error) {
	if overtake != "" {
		return []api.CreateGroupGoalRequest{{Type: api.GroupGoalTypeGroup, TargetGroupName: overtake}}, nil
	}

	requests := make([]api.CreateGroupGoalRequest, 0)
	for _, raw := range strings.Split(positions, ",") {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}

		position, err := strconv.Atoi(trimmed)
		if err != nil || position < 1 {
			return nil, fmt.Errorf("%q is not a valid position", trimmed)
		}

		requests = append(requests, api.CreateGroupGoalRequest{Type: api.GroupGoalTypePosition, TargetRank: position})
	}

	if len(requests) == 0 {
		return nil, errors.New("no positions given")
	}

	return requests, nil
}

func FindGroupByName(hz *client.Hazelmere, name string) (api.Group, error) {
	response, err := hz.Group.GetAllGroups()
	if err != nil {
		return api.Group{}, err
	}

	matches := make([]api.Group, 0, len(response.Groups))
	for _, g := range response.Groups {
		if strings.EqualFold(strings.TrimSpace(g.Name), strings.TrimSpace(name)) {
			matches = append(matches, g)
		}
	}

	switch len(matches) {
	case 0:
		return api.Group{}, fmt.Errorf("no tracked group named %q", name)
	case 1:
		return matches[0], nil
	default:
		return api.Group{}, fmt.Errorf("%q matches %d tracked groups; sizes differ", name, len(matches))
	}
}

func latestRank(hz *client.Hazelmere, groupId string) string {
	response, err := hz.GroupSnapshot.GetLatestSnapshotForGroup(groupId)
	if err != nil {
		return "-"
	}

	if !response.Snapshot.IsRanked() {
		return "unranked"
	}

	return fmt.Sprintf("%d", response.Snapshot.Rank)
}

func rankOrDash(rank int) string {
	if rank <= 0 {
		return "-"
	}

	return fmt.Sprintf("%d", rank)
}

func RunSet(env string, configPath string, args []string) error {
	flags := flag.NewFlagSet("group set", flag.ContinueOnError)
	cfg := clientcfg.Register(flags, env, configPath)
	id := flags.String("id", "", "group id")
	theme := flags.String("theme", "", "free-form theme, used to flavour celebration messages")
	discordChannel := flags.String("discord-channel", "", "discord channel id for this group's updates")
	trackingStatus := flags.String("tracking-status", "", "ENABLED or DISABLED")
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

	current, err := hz.Group.GetGroupById(*id)
	if err != nil {
		return err
	}
	existing := current.Group

	update := api.UpdateGroupRequest{
		Id:               existing.Id,
		Name:             existing.Name,
		Size:             existing.Size,
		GameMode:         existing.GameMode,
		Theme:            existing.Theme,
		DiscordChannelId: existing.DiscordChannelId,
		TrackingStatus:   existing.TrackingStatus,
	}

	changed := false
	var visitErr error
	flags.Visit(func(f *flag.Flag) {
		if visitErr != nil {
			return
		}
		switch f.Name {
		case "theme":
			fmt.Printf("theme: %q -> %q\n", existing.Theme, *theme)
			update.Theme = *theme
			changed = true
		case "discord-channel":
			fmt.Printf("discordChannelId: %s -> %s\n", existing.DiscordChannelId, *discordChannel)
			update.DiscordChannelId = *discordChannel
			changed = true
		case "tracking-status":
			status := api.TrackingStatus(strings.ToUpper(strings.TrimSpace(*trackingStatus)))
			if status != api.TrackingStatusEnabled && status != api.TrackingStatusDisabled {
				visitErr = fmt.Errorf("%q is not a valid tracking status; valid values: %s, %s", *trackingStatus, api.TrackingStatusEnabled, api.TrackingStatusDisabled)
				return
			}
			fmt.Printf("trackingStatus: %s -> %s\n", existing.TrackingStatus, status)
			update.TrackingStatus = status
			changed = true
		}
	})
	if visitErr != nil {
		return visitErr
	}

	if !changed {
		return errors.New("no fields supplied; pass at least one of -theme, -discord-channel, -tracking-status")
	}

	if !*apply {
		fmt.Println("Dry run; re-run with -apply to write.")
		return nil
	}

	updated, err := hz.Group.UpdateGroup(update)
	if err != nil {
		return err
	}

	fmt.Printf("Updated %s\n", updated.Group.Name)
	return nil
}

func RunDelete(env string, configPath string, args []string) error {
	flags := flag.NewFlagSet("group delete", flag.ContinueOnError)
	cfg := clientcfg.Register(flags, env, configPath)
	id := flags.String("id", "", "group id")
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

	current, err := hz.Group.GetGroupById(*id)
	if err != nil {
		return err
	}

	fmt.Printf("Would delete group %s (%s)\n", current.Group.Name, current.Group.Id)

	if !*apply {
		fmt.Println("Re-run with -apply to delete.")
		return nil
	}

	deleted, err := hz.Group.DeleteGroup(*id)
	if err != nil {
		return err
	}

	fmt.Printf("Deleted %s\n", deleted.Group.Name)
	return nil
}
