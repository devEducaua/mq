package main

import (
	"errors"
	"fmt"
	"mq/internal/commands"
	"mq/internal/config"
	"mq/internal/flags"
	"mq/internal/mpd"
	"os"
	"strings"
)

func main() {
	argv := os.Args[1:];
	err := parseCommandLineArguments(argv);
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %v\n", err);
		os.Exit(1); 
	}
}

func parseCommandLineArguments(argv []string) error {
	config, err := config.GetConfig();
	if err != nil {
		return err;
	}

	var command string = config.DefaultCommand;
	if len(argv) > 0 {
		command = argv[0];
	}

	switch command {
	case "toggle":
		err = mpd.RequestWithoutResponse("pause");
	case "prev":
		err = mpd.RequestWithoutResponse("previous");
	case "stop", "clear", "next", "update":
		err = mpd.RequestWithoutResponse(command);
	case "consume", "single", "random", "repeat":
		var mode string;
		if len(argv) == 2 {
			mode = lastArg(argv);
		}
		err = commands.ChangeState(command, mode);
	case "delete", "del":
		if len(argv) < 2 {
			return errors.New("command `delete` needs a argument: song id");
		}
		req := fmt.Sprintf("delete %v", lastArg(argv));
		err = mpd.RequestWithoutResponse(req);
	case "play":
		if len(argv) < 2 {
			return errors.New("command play needs a argument: song id");
		}
		req := fmt.Sprintf("play %v", lastArg(argv));
		err = mpd.RequestWithoutResponse(req);
	case "add":
		if len(argv) < 2 {
			return errors.New("command add needs a argument: URI");
		}

		f := make(flags.Flags);

		var noAlias bool;
		f.Var("no-alias", "n", &noAlias);
		if err := f.Parse(argv); err != nil {
			return err;
		}

		var uri string = lastArg(argv);
		if !noAlias && strings.HasPrefix(uri, ":") {
			uri, err = commands.ReadAlias(uri[1:]);
			if err != nil {
				return err;
			}
		}

		uri = mpd.EscapeMpd(uri);
		req := fmt.Sprintf("add %v", uri);
		err = mpd.RequestWithoutResponse(req);
	case "clearadd":
		if len(argv) < 2 {
			return errors.New("command clearadd needs a argument: URI");
		}

		f := make(flags.Flags);

		var noAlias bool;
		f.Var("no-alias", "n", &noAlias);
		if err := f.Parse(argv); err != nil {
			return err;
		}

		var uri string = lastArg(argv);
		if !noAlias && strings.HasPrefix(uri, ":") {
			uri, err = commands.ReadAlias(uri[1:]);
			if err != nil {
				return err;
			}
		}

		err = mpd.RequestWithoutResponse("clear");
		if err != nil {
			return err;
		}
		uri = mpd.EscapeMpd(uri);
		req := fmt.Sprintf("add %v", uri);
		err = mpd.RequestWithoutResponse(req);
	case "see":
		input := "/";
		if len(argv) == 2 {
			input = lastArg(argv);
		}
		err = commands.SeeCommand(input);

	case "list", "ls":
		err = commands.ListCommand();
	case "move", "mv":
		if len(argv) < 3 {
			return fmt.Errorf("command `%v` needs two arguments: `from` and `to` ", command);
		}
		from := argv[1];
		to := lastArg(argv);
		req := fmt.Sprintf("move %v %v", from, to);
		err = mpd.RequestWithoutResponse(req);
	case "status":
		plainResp, err := mpd.Request("status");
		if err != nil {
			return err;
		}
		if err := commands.PrintFormattedStatus(plainResp); err != nil {
			return err;
		}
	case "albumart":
		var (
			notify bool
			output string
		)
		f := make(flags.Flags);

		f.Var("notify", "n", &notify);
		f.Var("output", "o", &output);

		if err := f.Parse(argv); err != nil {
			return err;
		}

		err = commands.AlbumArt(notify, output);
	case "find":
		if len(argv) < 2 {
			return fmt.Errorf("command `%v` needs a arguments: value", command);
		}

		f := make(flags.Flags);

		var (
			not bool
			caseSensitive bool
			tag string
			expr string
		)

		f.Var("tag", "t", &tag);
		f.Var("expr", "e", &expr);
		f.Var("sensitive", "s", &caseSensitive);

		f.Var("not", "n", &not);

		if err := f.Parse(argv); err != nil {
			return err;
		}

		value := lastArg(argv);
		err = commands.Find(tag, expr, value, caseSensitive, not);
	case "alias":
		if len(argv) < 2 {
			return commands.ListAliases();
		}
		if len(argv) >= 3 {
			original := argv[1];
			alias := argv[2];
			return commands.AddAlias(original, alias);
		}
		return fmt.Errorf("command `%v` needs two arguments: `from` and `to` to add an alias", command);
	case "plain":
		if len(argv) < 2 {
			return fmt.Errorf("command `%v` needs a arguments: request", command);
		}
		resp, err := mpd.Request(argv[1]);
		if err != nil {
			return err;
		}
		fmt.Println(resp);
	case "count":
		if len(argv) < 2 {
			return fmt.Errorf("command `%v` needs a arguments: albumpath", command);
		}

		f := make(flags.Flags);

		var noAlias bool;

		f.Var("no-alias", "n", &noAlias);

		if err := f.Parse(argv); err != nil {
			return err;
		}

		var uri string = argv[len(argv)-1];
		if !noAlias && strings.HasPrefix(uri, ":") {
			uri, err = commands.ReadAlias(uri[1:]);
			if err != nil {
				return err;
			}
		}

		uri = mpd.EscapeMpd(uri);
		req := fmt.Sprintf("listallinfo %v", uri);
		resp, err := mpd.Request(req);
		if err != nil {
			return err;
		}
		songs, err := mpd.ParseInfoResponse(resp);
		if err != nil {
			return err;
		}
		count := 0;
		for i := range songs {
			count += songs[i].Time;
		}
		fmt.Println(commands.FormatDuration(float64(count)));
	case "--help":
		err = commands.RunExternalCommand(true, "man", "mq(1)");
	default:
		return fmt.Errorf("command doesn't exist: %v", argv[0]);
	}

	if err != nil {
		return err;
	}
	
	return nil;
}

func lastArg(argv []string) string {
	return argv[len(argv)-1];
}

