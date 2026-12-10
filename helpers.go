package main

import (
	"fmt"
	"os"

	"github.com/brunodasilvalenga/act/internal/aws"
	"github.com/brunodasilvalenga/act/internal/tui"
)

// parseTags extracts --tag key=value flags from args, returns remaining args and tags.

func parseTags(args []string) ([]string, []string) {
	var remaining []string
	var tags []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--tag" || args[i] == "-tag" {
			if i+1 < len(args) {
				i++
				tags = append(tags, args[i])
			}
		} else {
			remaining = append(remaining, args[i])
		}
	}
	return remaining, tags
}

// parseDirectory extracts a --directory flag from args wherever it appears,
// returning the remaining args and the directory ID ("" if not given).
func parseDirectory(args []string) ([]string, string) {
	var remaining []string
	var directory string
	for i := 0; i < len(args); i++ {
		if args[i] == "--directory" || args[i] == "-directory" {
			if i+1 < len(args) {
				i++
				directory = args[i]
			}
		} else {
			remaining = append(remaining, args[i])
		}
	}
	return remaining, directory
}

func pickInstance(loadFunc func() ([]aws.Instance, error)) string {
	selected, err := tui.Run(loadFunc)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	if selected == nil {
		os.Exit(0)
	}
	return selected.InstanceID
}

// pickECSCluster resolves the target ECS cluster: it returns clusterFlag
// unchanged if non-empty, otherwise it lists clusters and runs the
// interactive picker. It exits the process (0) if there are no clusters or
// the user quits the picker without selecting, and exits (1) on a list or
// picker error — matching the behavior every call site had before this
// helper was extracted.
func pickECSCluster(profile, region, clusterFlag string) string {
	if clusterFlag != "" {
		return clusterFlag
	}

	clusters, err := aws.ListECSClusters(profile, region)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing clusters: %v\n", err)
		os.Exit(1)
	}
	if len(clusters) == 0 {
		fmt.Fprintf(os.Stderr, "No ECS clusters found.\n")
		os.Exit(0)
	}

	picked, err := tui.RunPicker("Select ECS Cluster", clusters)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	if picked == "" {
		os.Exit(0)
	}
	return picked
}

func parseCommands(args []string) ([]string, []string) {
	var remaining []string
	var commands []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--command" || args[i] == "-command" {
			if i+1 < len(args) {
				i++
				commands = append(commands, args[i])
			}
		} else {
			remaining = append(remaining, args[i])
		}
	}
	return remaining, commands
}
