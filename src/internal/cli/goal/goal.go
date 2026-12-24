package goal

import (
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/ctfloyd/hazelmere-api/src/internal/cli/clientcfg"
	groupcli "github.com/ctfloyd/hazelmere-api/src/internal/cli/group"
	"github.com/ctfloyd/hazelmere-api/src/pkg/api"
	"github.com/ctfloyd/hazelmere-api/src/pkg/client"
)

func RunCancel(env string, configPath string, args []string) error {
	flags := flag.NewFlagSet("goal cancel", flag.ContinueOnError)
	cfg := clientcfg.Register(flags, env, configPath)
	groupName := flags.String("group", "", "tracked group name")
	position := flags.Int("position", 0, "queue position (1-based)")
	apply := flags.Bool("apply", false, "write the change; without it the command only reports what it would do")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if strings.TrimSpace(*groupName) == "" {
		return errors.New("-group is required")
	}
	if *position < 1 {
		return errors.New("-position must be 1 or greater")
	}

	hz, err := cfg.Client()
	if err != nil {
		return err
	}

	target, err := groupcli.FindGroupByName(hz, *groupName)
	if err != nil {
		return err
	}

	goalToCancel, err := resolvePosition(hz, target.Id, *position)
	if err != nil {
		return err
	}

	fmt.Printf("%s position %d: %s (%s) -> %s\n", target.Name, *position, goalToCancel.Describe(), goalToCancel.Status, api.GroupGoalStatusCancelled)

	if !*apply {
		fmt.Println("Re-run with -apply to write.")
		return nil
	}

	updated, err := hz.GroupGoal.Cancel(goalToCancel.Id)
	if err != nil {
		return err
	}

	fmt.Printf("Cancelled %s\n", updated.Goal.Describe())
	return nil
}

func RunMove(env string, configPath string, args []string) error {
	flags := flag.NewFlagSet("goal move", flag.ContinueOnError)
	cfg := clientcfg.Register(flags, env, configPath)
	groupName := flags.String("group", "", "tracked group name")
	position := flags.Int("position", 0, "current queue position (1-based)")
	to := flags.Int("to", 0, "destination queue position (1-based)")
	apply := flags.Bool("apply", false, "write the change; without it the command only reports what it would do")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if strings.TrimSpace(*groupName) == "" {
		return errors.New("-group is required")
	}
	if *position < 1 {
		return errors.New("-position must be 1 or greater")
	}
	if *to < 1 {
		return errors.New("-to must be 1 or greater")
	}

	hz, err := cfg.Client()
	if err != nil {
		return err
	}

	target, err := groupcli.FindGroupByName(hz, *groupName)
	if err != nil {
		return err
	}

	goalToMove, err := resolvePosition(hz, target.Id, *position)
	if err != nil {
		return err
	}

	fmt.Printf("%s: %s sequence %d -> %d\n", target.Name, goalToMove.Describe(), goalToMove.Sequence, *to)

	if !*apply {
		fmt.Println("Re-run with -apply to write.")
		return nil
	}

	updated, err := hz.GroupGoal.Reorder(goalToMove.Id, api.ReorderGroupGoalRequest{Sequence: *to})
	if err != nil {
		return err
	}

	fmt.Printf("Moved %s to sequence %d\n", updated.Goal.Describe(), updated.Goal.Sequence)
	return nil
}

func RunRetarget(env string, configPath string, args []string) error {
	flags := flag.NewFlagSet("goal retarget", flag.ContinueOnError)
	cfg := clientcfg.Register(flags, env, configPath)
	groupName := flags.String("group", "", "tracked group name")
	position := flags.Int("position", 0, "queue position (1-based)")
	targetRank := flags.Int("target-rank", 0, "break into this rank")
	overtake := flags.String("overtake", "", "target another group by name")
	apply := flags.Bool("apply", false, "write the change; without it the command only reports what it would do")
	if err := flags.Parse(args); err != nil {
		return err
	}

	if strings.TrimSpace(*groupName) == "" {
		return errors.New("-group is required")
	}
	if *position < 1 {
		return errors.New("-position must be 1 or greater")
	}
	if (*targetRank == 0) == (strings.TrimSpace(*overtake) == "") {
		return errors.New("give exactly one of -target-rank or -overtake")
	}

	hz, err := cfg.Client()
	if err != nil {
		return err
	}

	target, err := groupcli.FindGroupByName(hz, *groupName)
	if err != nil {
		return err
	}

	goalToRetarget, err := resolvePosition(hz, target.Id, *position)
	if err != nil {
		return err
	}

	request := api.RetargetGroupGoalRequest{TargetRank: *targetRank, TargetGroupName: *overtake}
	fmt.Printf("%s: %s -> %s\n", target.Name, goalToRetarget.Describe(), describeRetarget(request))

	if !*apply {
		fmt.Println("Re-run with -apply to write.")
		return nil
	}

	updated, err := hz.GroupGoal.Retarget(goalToRetarget.Id, request)
	if err != nil {
		return err
	}

	fmt.Printf("Retargeted to %s\n", updated.Goal.Describe())
	return nil
}

func describeRetarget(request api.RetargetGroupGoalRequest) string {
	if request.TargetGroupName != "" {
		return "overtake " + request.TargetGroupName
	}
	return fmt.Sprintf("break into the top %d", request.TargetRank)
}

func resolvePosition(hz *client.Hazelmere, groupId string, position int) (api.GroupGoal, error) {
	response, err := hz.GroupGoal.GetGoalsForGroup(groupId)
	if err != nil {
		return api.GroupGoal{}, err
	}

	if position < 1 || position > len(response.Goals) {
		return api.GroupGoal{}, fmt.Errorf("position %d is out of range; the group has %d goal(s)", position, len(response.Goals))
	}

	return response.Goals[position-1], nil
}
