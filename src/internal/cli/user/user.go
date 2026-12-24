package user

import (
	"flag"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/ctfloyd/hazelmere-api/src/internal/cli/clientcfg"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-api/src/pkg/client"
)

func RunDisableDormant(args []string) error {
	flags := flag.NewFlagSet("user disable-dormant", flag.ContinueOnError)
	cfg := clientcfg.Register(flags)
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
