package main

import (
	"fmt"
	"github.com/ctfloyd/hazelmere-api/src/internal/cli/backfill"
	"github.com/ctfloyd/hazelmere-api/src/internal/cli/dump"
	"github.com/ctfloyd/hazelmere-api/src/internal/cli/fix"
	groupcli "github.com/ctfloyd/hazelmere-api/src/internal/cli/group"
	indexcli "github.com/ctfloyd/hazelmere-api/src/internal/cli/index"
	"github.com/ctfloyd/hazelmere-api/src/internal/cli/serve"
	usercli "github.com/ctfloyd/hazelmere-api/src/internal/cli/user"
	"os"
)

const usage = `hazelmere - Hazelmere API CLI

Usage:
  hazelmere <command> [arguments]

Commands:
  serve                Start the API server
  dump                 Dump all database collections to JSON files
  backfill deltas      Backfill delta records from snapshots
  backfill snapshots   Backfill snapshots from Wise Old Man
  backfill discord-channel  Assign the default Discord channel to users missing one
  backfill message-status   Give users without a message status the default
  backfill goal-target-holder  Add holder fields to goals that predate them
  fix snapshot-xp      Fix snapshot experience change values
  group add            Track a new group ironman group
  group list           List tracked groups and their latest rank
  group goal           Queue a goal for a group
  group goals          List a group's goals
  user disable-dormant Silence daily messages for users with no recent gains
  index ensure         Create missing database indexes

Options:
  -h, --help           Show this help message
  -c, --config PATH    Path to config file (default: config/dev.json)

Examples:
  hazelmere serve
  hazelmere serve -c config/prod.json
  hazelmere dump
  hazelmere dump ~/backups/hazelmere
  hazelmere backfill deltas
  hazelmere backfill snapshots
  hazelmere backfill discord-channel
  hazelmere fix snapshot-xp
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		os.Exit(0)
	}

	cmd := os.Args[1]

	if cmd == "-h" || cmd == "--help" || cmd == "help" {
		fmt.Print(usage)
		os.Exit(0)
	}

	args := os.Args[2:]
	configPath := "config/dev.json"

	var filteredArgs []string
	for i := 0; i < len(args); i++ {
		if args[i] == "-c" || args[i] == "--config" {
			if i+1 < len(args) {
				configPath = args[i+1]
				i++
			} else {
				fmt.Fprintf(os.Stderr, "Error: %s requires a path argument\n", args[i])
				os.Exit(1)
			}
		} else {
			filteredArgs = append(filteredArgs, args[i])
		}
	}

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
			fmt.Fprintln(os.Stderr, "Error: user requires a subcommand (disable-dormant)")
			fmt.Fprintln(os.Stderr, "Usage: hazelmere user <disable-dormant>")
			os.Exit(1)
		}
		subcmd := filteredArgs[0]
		subargs := filteredArgs[1:]
		switch subcmd {
		case "disable-dormant":
			err = usercli.RunDisableDormant(subargs)
		default:
			fmt.Fprintf(os.Stderr, "Error: unknown user subcommand: %s\n", subcmd)
			fmt.Fprintln(os.Stderr, "Available: disable-dormant")
			os.Exit(1)
		}

	case "group":
		if len(filteredArgs) < 1 {
			fmt.Fprintln(os.Stderr, "Error: group requires a subcommand (add, list, goal, goals)")
			fmt.Fprintln(os.Stderr, "Usage: hazelmere group <add|list|goal|goals>")
			os.Exit(1)
		}
		subcmd := filteredArgs[0]
		subargs := filteredArgs[1:]
		switch subcmd {
		case "add":
			err = groupcli.RunAdd(subargs)
		case "list":
			err = groupcli.RunList(subargs)
		case "goal":
			err = groupcli.RunGoal(subargs)
		case "goals":
			err = groupcli.RunGoals(subargs)
		default:
			fmt.Fprintf(os.Stderr, "Error: unknown group subcommand: %s\n", subcmd)
			fmt.Fprintln(os.Stderr, "Available: add, list, goal, goals")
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
