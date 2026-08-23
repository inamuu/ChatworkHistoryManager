package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/inamuu/ChatworkHistoryManager/internal/chatwork"
	"github.com/inamuu/ChatworkHistoryManager/internal/dotenv"
	"github.com/inamuu/ChatworkHistoryManager/internal/export"
	"github.com/inamuu/ChatworkHistoryManager/internal/storage"
)

func main() {
	os.Exit(run())
}

func run() int {
	// Allow local runs without permanently exporting env vars.
	// .env is ignored by git via .gitignore.
	_ = dotenv.Load(".env", ".env.local")

	if len(os.Args) < 2 {
		printUsage()
		return 2
	}

	token := os.Getenv("CHATWORK_API_TOKEN")
	if token == "" {
		token = os.Getenv("CHATWORK_TOKEN")
	}
	if token == "" {
		fmt.Fprintln(os.Stderr, "CHATWORK_API_TOKEN (or CHATWORK_TOKEN) is required")
		return 2
	}

	cmd := os.Args[1]
	switch cmd {
	case "rooms":
		return runRooms(token, os.Args[2:])
	case "backup":
		return runBackup(token, os.Args[2:])
	case "help", "-h", "--help":
		printUsage()
		return 0
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", cmd)
		printUsage()
		return 2
	}
}

func printUsage() {
	fmt.Fprint(os.Stderr, `cwbackup: Chatwork message backup tool

Usage:
  cwbackup rooms --out data
  cwbackup backup --room <room_id> --out data [--force] [--export=1]
  cwbackup backup --all --out data [--force] [--export=1]

Note:
  Chatwork API can return at most the latest 100 messages per room.
  Run backup regularly to accumulate subsequent messages locally.

Env:
  CHATWORK_API_TOKEN (or CHATWORK_TOKEN)
`)
}

func runRooms(token string, args []string) int {
	fs := flag.NewFlagSet("rooms", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	outDir := fs.String("out", "data", "output directory")
	timeout := fs.Duration("timeout", 30*time.Second, "request timeout")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	c := chatwork.NewClient(token)
	rooms, err := c.ListRooms(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	if err := storage.WriteRooms(*outDir, rooms); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}

func runBackup(token string, args []string) int {
	fs := flag.NewFlagSet("backup", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	outDir := fs.String("out", "data", "output directory")
	roomID := fs.Int("room", 0, "room id")
	all := fs.Bool("all", false, "backup all rooms (refreshes rooms.json automatically)")
	force := fs.Bool("force", true, "force=1 (typically returns latest messages)")
	exportFlag := fs.Bool("export", true, "export messages.txt and index.html")
	timeout := fs.Duration("timeout", 60*time.Second, "request timeout")
	sleep := fs.Duration("sleep", 300*time.Millisecond, "sleep between rooms (for --all)")

	if err := fs.Parse(args); err != nil {
		return 2
	}

	if !*all && *roomID == 0 {
		fmt.Fprintln(os.Stderr, "either --room or --all is required")
		return 2
	}
	if *all && *roomID != 0 {
		fmt.Fprintln(os.Stderr, "use only one of --room or --all")
		return 2
	}

	c := chatwork.NewClient(token)

	var roomIDs []int
	if *all {
		ctx, cancel := context.WithTimeout(context.Background(), *timeout)
		rooms, err := c.ListRooms(ctx)
		cancel()
		if err != nil {
			fmt.Fprintf(os.Stderr, "refresh rooms: %v; using cached rooms.json\n", err)
			rooms, err = storage.ReadRooms(*outDir)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
		} else if err := storage.WriteRooms(*outDir, rooms); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		for _, r := range rooms {
			roomIDs = append(roomIDs, r.RoomID)
		}
	} else {
		roomIDs = []int{*roomID}
	}

	failed := false
	for i, rid := range roomIDs {
		ctx, cancel := context.WithTimeout(context.Background(), *timeout)
		result, err := c.ListMessages(ctx, rid, *force)
		cancel()
		if err != nil {
			fmt.Fprintf(os.Stderr, "room %d: %v\n", rid, err)
			failed = true
		} else {
			if result.Limited {
				fmt.Fprintf(os.Stderr, "room %d: Chatwork plan limitation is applied", rid)
				if result.LimitationSummary != "" {
					fmt.Fprintf(os.Stderr, ": %s", result.LimitationSummary)
				}
				fmt.Fprintln(os.Stderr)
			}
			if len(result.Messages) == 100 {
				fmt.Fprintf(os.Stderr, "room %d: fetched the API maximum of 100 messages; older uncollected messages cannot be retrieved through this endpoint\n", rid)
			}

			merged, delta, err := storage.MergeRoomMessagesDelta(*outDir, rid, result.Messages)
			if err != nil {
				fmt.Fprintf(os.Stderr, "room %d: %v\n", rid, err)
				failed = true
			} else if *exportFlag {
				if err := export.WriteRoomText(*outDir, rid, merged, delta); err != nil {
					fmt.Fprintf(os.Stderr, "room %d: %v\n", rid, err)
					failed = true
				} else if err := export.WriteRoomHTML(*outDir, rid, merged); err != nil {
					fmt.Fprintf(os.Stderr, "room %d: %v\n", rid, err)
					failed = true
				}
			}
		}

		if *all && i != len(roomIDs)-1 && *sleep > 0 {
			time.Sleep(*sleep)
		}
	}

	if failed {
		return 1
	}
	return 0
}
