package main

import (
	"fmt"
	"github.com/ctfloyd/hazelmere-api/src/internal/cli/backfill"
	configcli "github.com/ctfloyd/hazelmere-api/src/internal/cli/config"
	"github.com/ctfloyd/hazelmere-api/src/internal/cli/dump"
	"github.com/ctfloyd/hazelmere-api/src/internal/cli/envcfg"
	"github.com/ctfloyd/hazelmere-api/src/internal/cli/fix"
	goalcli "github.com/ctfloyd/hazelmere-api/src/internal/cli/goal"
	groupcli "github.com/ctfloyd/hazelmere-api/src/internal/cli/group"
	indexcli "github.com/ctfloyd/hazelmere-api/src/internal/cli/index"
	"github.com/ctfloyd/hazelmere-api/src/internal/cli/serve"
	snapshotcli "github.com/ctfloyd/hazelmere-api/src/internal/cli/snapshot"
	usercli "github.com/ctfloyd/hazelmere-api/src/internal/cli/user"
	"os"
)

const usage = `hazelmere - Hazelmere API CLI

Usage:
  hazelmere <command> [arguments]

Commands:
  serve                       Start the API server
  dump                        Dump all database collections to JSON files
  backfill deltas             Backfill delta records from snapshots
  backfill snapshots          Backfill snapshots from Wise Old Man
  backfill discord-channel    Assign the default Discord channel to users missing one
  backfill message-status     Give users without a message status the default
  backfill goal-target-holder Add holder fields to goals that predate them
  fix snapshot-xp             Fix snapshot experience change values
  group add                   Track a new group ironman group
  group list                  List tracked groups and their latest rank
  group goal                  Queue a goal for a group
  group goals                 List a group's goals
  group set                   Edit one or more fields on a tracked group
  group delete                Delete a tracked group
  user disable-dormant        Silence daily messages for users with no recent gains
  user set                    Edit one or more fields on a user
  user delete                 Delete a user
  snapshot set-skill          Edit one skill on a hiscore snapshot
  snapshot delete             Delete a hiscore snapshot
  goal cancel                 Cancel a queued group goal by queue position
  goal move                   Move a queued group goal to a new queue position
  goal retarget               Change what a queued group goal targets
  config show                 Print the resolved environment, host and token source
  index ensure                Create missing database indexes

Options:
  -h, --help           Show this help message
  -c, --config PATH    Path to config file (default: config/dev.json)
  --env NAME           Environment to resolve config path and API host from (default: dev)

Examples:
  hazelmere serve
  hazelmere serve -c config/prod.json
  hazelmere dump
  hazelmere dump ~/backups/hazelmere
  hazelmere backfill deltas
  hazelmere backfill snapshots
  hazelmere backfill discord-channel
  hazelmere fix snapshot-xp
  hazelmere --env prod group list
  hazelmere --env prod user set -id <uuid> -message-status DISABLED -apply
  hazelmere --env prod group set -id <uuid> -theme pimps -apply
  hazelmere --env prod group delete -id <uuid> -apply
  hazelmere --env prod snapshot set-skill -id <uuid> -skill attack -level 99 -xp 13034431 -apply
  hazelmere --env prod snapshot delete -id <uuid> -apply
  hazelmere --env prod goal cancel -group PIMPSHRIMP -position 2 -apply
  hazelmere --env prod goal move -group PIMPSHRIMP -position 2 -to 1 -apply
  hazelmere --env prod goal retarget -group PIMPSHRIMP -position 2 -target-rank 300 -apply
  hazelmere --env prod config show
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(0)
	}

	if os.Args[1] == "-h" || os.Args[1] == "--help" || os.Args[1] == "help" {
		fmt.Print(usage)
		os.Exit(0)
	}

	args := os.Args[1:]
	var explicitConfigPath string
	var envFlagValue string

	var filteredArgs []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-c", "--config":
			if i+1 < len(args) {
				explicitConfigPath = args[i+1]
				i++
			} else {
				fmt.Fprintf(os.Stderr, "Error: %s requires a path argument\n", args[i])
				os.Exit(1)
			}
		case "-env", "--env":
			if i+1 < len(args) {
				envFlagValue = args[i+1]
				i++
			} else {
				fmt.Fprintf(os.Stderr, "Error: %s requires an environment name\n", args[i])
				os.Exit(1)
			}
		default:
			filteredArgs = append(filteredArgs, args[i])
		}
	}

	if len(filteredArgs) < 1 {
		fmt.Print(usage)
		os.Exit(0)
	}

	cmd := filteredArgs[0]
	filteredArgs = filteredArgs[1:]

	env := envFlagValue
	if env == "" {
		env = envcfg.DefaultEnv
	}

	if err := envcfg.ValidateEnv(env); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	configPath := envcfg.ConfigPath(env, explicitConfigPath)

	var err error
	switch cmd {
	case "serve":
		err = serve.Run(configPath, filteredArgs)

	case "dump":
		err = dump.Run(configPath, filteredArgs)

	case "backfill":
		if len(filteredArgs) < 1 {
			fmt.Fprintln(os.Stderr, "Error: backfill requires a subcommand (deltas, snapshots, discord-channel, message-status)")
			fmt.Fprintln(os.Stderr, "Usage: hazelmere backfill <deltas|snapshots|discord-channel>")
			os.Exit(1)
		}
		subcmd := filteredArgs[0]
		subargs := filteredArgs[1:]
		switch subcmd {
		case "deltas":
			err = backfill.RunDeltas(configPath, subargs)
		case "snapshots":
			err = backfill.RunSnapshots(configPath, subargs)
		case "discord-channel":
			err = backfill.RunDiscordChannel(configPath, subargs)
		case "message-status":
			err = backfill.RunMessageStatus(configPath, subargs)
		case "goal-target-holder":
			err = backfill.RunGoalTargetHolder(configPath, subargs)
		default:
			fmt.Fprintf(os.Stderr, "Error: unknown backfill subcommand: %s\n", subcmd)
			fmt.Fprintln(os.Stderr, "Available: deltas, snapshots, discord-channel")
			os.Exit(1)
		}

	case "fix":
		if len(filteredArgs) < 1 {
			fmt.Fprintln(os.Stderr, "Error: fix requires a subcommand (snapshot-xp)")
			fmt.Fprintln(os.Stderr, "Usage: hazelmere fix <snapshot-xp>")
			os.Exit(1)
		}
		subcmd := filteredArgs[0]
		subargs := filteredArgs[1:]
		switch subcmd {
		case "snapshot-xp":
			err = fix.RunSnapshotXP(configPath, subargs)
		default:
			fmt.Fprintf(os.Stderr, "Error: unknown fix subcommand: %s\n", subcmd)
			fmt.Fprintln(os.Stderr, "Available: snapshot-xp")
			os.Exit(1)
		}

	case "index":
		if len(filteredArgs) < 1 {
			fmt.Fprintln(os.Stderr, "Error: index requires a subcommand (ensure)")
			fmt.Fprintln(os.Stderr, "Usage: hazelmere index <ensure>")
			os.Exit(1)
		}
		switch filteredArgs[0] {
		case "ensure":
			err = indexcli.RunEnsure(configPath, filteredArgs[1:])
		default:
			fmt.Fprintf(os.Stderr, "Error: unknown index subcommand: %s\n", filteredArgs[0])
			fmt.Fprintln(os.Stderr, "Available: ensure")
			os.Exit(1)
		}

	case "user":
		if len(filteredArgs) < 1 {
			fmt.Fprintln(os.Stderr, "Error: user requires a subcommand (disable-dormant, set, delete)")
			fmt.Fprintln(os.Stderr, "Usage: hazelmere user <disable-dormant|set|delete>")
			os.Exit(1)
		}
		subcmd := filteredArgs[0]
		subargs := filteredArgs[1:]
		switch subcmd {
		case "disable-dormant":
			err = usercli.RunDisableDormant(env, configPath, subargs)
		case "set":
			err = usercli.RunSet(env, configPath, subargs)
		case "delete":
			err = usercli.RunDelete(env, configPath, subargs)
		default:
			fmt.Fprintf(os.Stderr, "Error: unknown user subcommand: %s\n", subcmd)
			fmt.Fprintln(os.Stderr, "Available: disable-dormant, set, delete")
			os.Exit(1)
		}

	case "group":
		if len(filteredArgs) < 1 {
			fmt.Fprintln(os.Stderr, "Error: group requires a subcommand (add, list, goal, goals, set, delete)")
			fmt.Fprintln(os.Stderr, "Usage: hazelmere group <add|list|goal|goals|set|delete>")
			os.Exit(1)
		}
		subcmd := filteredArgs[0]
		subargs := filteredArgs[1:]
		switch subcmd {
		case "add":
			err = groupcli.RunAdd(env, configPath, subargs)
		case "list":
			err = groupcli.RunList(env, configPath, subargs)
		case "goal":
			err = groupcli.RunGoal(env, configPath, subargs)
		case "goals":
			err = groupcli.RunGoals(env, configPath, subargs)
		case "set":
			err = groupcli.RunSet(env, configPath, subargs)
		case "delete":
			err = groupcli.RunDelete(env, configPath, subargs)
		default:
			fmt.Fprintf(os.Stderr, "Error: unknown group subcommand: %s\n", subcmd)
			fmt.Fprintln(os.Stderr, "Available: add, list, goal, goals, set, delete")
			os.Exit(1)
		}

	case "snapshot":
		if len(filteredArgs) < 1 {
			fmt.Fprintln(os.Stderr, "Error: snapshot requires a subcommand (set-skill, delete)")
			fmt.Fprintln(os.Stderr, "Usage: hazelmere snapshot <set-skill|delete>")
			os.Exit(1)
		}
		subcmd := filteredArgs[0]
		subargs := filteredArgs[1:]
		switch subcmd {
		case "set-skill":
			err = snapshotcli.RunSetSkill(env, configPath, subargs)
		case "delete":
			err = snapshotcli.RunDelete(env, configPath, subargs)
		default:
			fmt.Fprintf(os.Stderr, "Error: unknown snapshot subcommand: %s\n", subcmd)
			fmt.Fprintln(os.Stderr, "Available: set-skill, delete")
			os.Exit(1)
		}

	case "goal":
		if len(filteredArgs) < 1 {
			fmt.Fprintln(os.Stderr, "Error: goal requires a subcommand (cancel, move, retarget)")
			fmt.Fprintln(os.Stderr, "Usage: hazelmere goal <cancel|move|retarget>")
			os.Exit(1)
		}
		subcmd := filteredArgs[0]
		subargs := filteredArgs[1:]
		switch subcmd {
		case "cancel":
			err = goalcli.RunCancel(env, configPath, subargs)
		case "move":
			err = goalcli.RunMove(env, configPath, subargs)
		case "retarget":
			err = goalcli.RunRetarget(env, configPath, subargs)
		default:
			fmt.Fprintf(os.Stderr, "Error: unknown goal subcommand: %s\n", subcmd)
			fmt.Fprintln(os.Stderr, "Available: cancel, move, retarget")
			os.Exit(1)
		}

	case "config":
		if len(filteredArgs) < 1 {
			fmt.Fprintln(os.Stderr, "Error: config requires a subcommand (show)")
			fmt.Fprintln(os.Stderr, "Usage: hazelmere config <show>")
			os.Exit(1)
		}
		subcmd := filteredArgs[0]
		subargs := filteredArgs[1:]
		switch subcmd {
		case "show":
			err = configcli.RunShow(env, configPath, subargs)
		default:
			fmt.Fprintf(os.Stderr, "Error: unknown config subcommand: %s\n", subcmd)
			fmt.Fprintln(os.Stderr, "Available: show")
			os.Exit(1)
		}

	default:
		fmt.Fprintf(os.Stderr, "Error: unknown command: %s\n", cmd)
		fmt.Fprintln(os.Stderr, "Run 'hazelmere --help' for usage")
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
