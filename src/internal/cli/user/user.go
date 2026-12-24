package user

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/ctfloyd/hazelmere-api/src/internal/cli/clientcfg"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-api/src/pkg/client"
)

func RunDisableDormant(env string, configPath string, args []string) error {
	flags := flag.NewFlagSet("user disable-dormant", flag.ContinueOnError)
	cfg := clientcfg.Register(flags, env, configPath)
	days := flags.Int("days", 30, "a user with no overall experience gain in this many days is silenced")
	apply := flags.Bool("apply", false, "write the change; without it the command only reports what it would do")
	if err := flags.Parse(args); err != nil {
		return err
	}

	hz, err := cfg.Client()
	if err != nil {
		return err
	}

	response, err := hz.User.GetAllUsers()
	if err != nil {
		return err
	}

	cutoff := time.Now().AddDate(0, 0, -*days)
	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "USER\tGAINED\tMESSAGES")

	changed := 0
	for _, u := range response.Users {
		gained, err := hasGainedSince(hz, u.Id, cutoff)
		if err != nil {
			fmt.Fprintf(writer, "%s\tunknown\tunchanged (%v)\n", u.RunescapeName, err)
			continue
		}

		desired := api.MessageStatusEnabled
		verb := "enable"
		if !gained {
			desired = api.MessageStatusDisabled
			verb = "disable"
		}

		if api.MessageStatusFromValue(string(u.MessageStatus)) == desired {
			fmt.Fprintf(writer, "%s\t%v\tunchanged\n", u.RunescapeName, gained)
			continue
		}

		if !*apply {
			changed++
			fmt.Fprintf(writer, "%s\t%v\twould %s\n", u.RunescapeName, gained, verb)
			continue
		}

		if _, err := hz.User.UpdateUser(api.UpdateUserRequest{
			Id:               u.Id,
			RunescapeName:    u.RunescapeName,
			TrackingStatus:   u.TrackingStatus,
			AccountType:      u.AccountType,
			DiscordChannelId: u.DiscordChannelId,
			MessageStatus:    desired,
		}); err != nil {
			fmt.Fprintf(writer, "%s\t%v\tfailed (%v)\n", u.RunescapeName, gained, err)
			continue
		}

		changed++
		fmt.Fprintf(writer, "%s\t%v\t%sd\n", u.RunescapeName, gained, verb)
	}

	if err := writer.Flush(); err != nil {
		return err
	}

	if !*apply && changed > 0 {
		fmt.Printf("\n%d user(s) would change. Re-run with -apply to write.\n", changed)
	}

	return nil
}

func hasGainedSince(hz *client.Hazelmere, userId string, cutoff time.Time) (bool, error) {
	latest, err := hz.Snapshot.GetSnapshotForUserNearestTimestamp(userId, time.Now().UnixMilli())
	if err != nil {
		return false, err
	}

	earlier, err := hz.Snapshot.GetSnapshotForUserNearestTimestamp(userId, cutoff.UnixMilli())
	if err != nil {
		return false, err
	}

	return hasGained(latest.Snapshot, earlier.Snapshot, cutoff), nil
}

func hasGained(latest api.HiscoreSnapshot, earlier api.HiscoreSnapshot, cutoff time.Time) bool {
	if earlier.Id == latest.Id {
		return latest.Timestamp.After(cutoff)
	}

	return overallExperience(latest) > overallExperience(earlier)
}

func overallExperience(snapshot api.HiscoreSnapshot) int {
	for _, skill := range snapshot.Skills {
		if skill.ActivityType == api.ActivityTypeOverall {
			return skill.Experience
		}
	}

	return 0
}

func RunSet(env string, configPath string, args []string) error {
	flags := flag.NewFlagSet("user set", flag.ContinueOnError)
	cfg := clientcfg.Register(flags, env, configPath)
	id := flags.String("id", "", "user id")
	messageStatus := flags.String("message-status", "", "ENABLED or DISABLED")
	discordChannel := flags.String("discord-channel", "", "discord channel id")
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

	current, err := hz.User.GetUserById(*id)
	if err != nil {
		return err
	}
	existing := current.User

	update := api.UpdateUserRequest{
		Id:               existing.Id,
		RunescapeName:    existing.RunescapeName,
		TrackingStatus:   existing.TrackingStatus,
		AccountType:      existing.AccountType,
		DiscordChannelId: existing.DiscordChannelId,
		MessageStatus:    existing.MessageStatus,
	}

	changed := false
	var visitErr error
	flags.Visit(func(f *flag.Flag) {
		if visitErr != nil {
			return
		}
		switch f.Name {
		case "message-status":
			status := api.MessageStatus(strings.ToUpper(strings.TrimSpace(*messageStatus)))
			if status != api.MessageStatusEnabled && status != api.MessageStatusDisabled {
				visitErr = fmt.Errorf("%q is not a valid message status; valid values: %s, %s", *messageStatus, api.MessageStatusEnabled, api.MessageStatusDisabled)
				return
			}
			fmt.Printf("messageStatus: %s -> %s\n", existing.MessageStatus, status)
			update.MessageStatus = status
			changed = true
		case "discord-channel":
			fmt.Printf("discordChannelId: %s -> %s\n", existing.DiscordChannelId, *discordChannel)
			update.DiscordChannelId = *discordChannel
			changed = true
		}
	})
	if visitErr != nil {
		return visitErr
	}

	if !changed {
		return errors.New("no fields supplied; pass at least one of -message-status, -discord-channel")
	}

	if !*apply {
		fmt.Println("Dry run; re-run with -apply to write.")
		return nil
	}

	updated, err := hz.User.UpdateUser(update)
	if err != nil {
		return err
	}

	fmt.Printf("Updated %s\n", updated.User.RunescapeName)
	return nil
}

func RunDelete(env string, configPath string, args []string) error {
	flags := flag.NewFlagSet("user delete", flag.ContinueOnError)
	cfg := clientcfg.Register(flags, env, configPath)
	id := flags.String("id", "", "user id")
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

	current, err := hz.User.GetUserById(*id)
	if err != nil {
		return err
	}

	fmt.Printf("Would delete user %s (%s)\n", current.User.RunescapeName, current.User.Id)

	if !*apply {
		fmt.Println("Re-run with -apply to delete.")
		return nil
	}

	deleted, err := hz.User.DeleteUser(*id)
	if err != nil {
		return err
	}

	fmt.Printf("Deleted %s\n", deleted.User.RunescapeName)
	return nil
}
