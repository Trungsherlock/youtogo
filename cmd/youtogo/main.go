package main

import (
	"context"
	"fmt"
	"os"

	"github.com/alecthomas/kong"
	"github.com/fatih/color"

	"github.com/Trungsherlock/youtogo/internal/auth"
	"github.com/Trungsherlock/youtogo/internal/youtube"
)

type CLI struct {
	Auth	AuthCmd `cmd:"" help:"Manage authentication."`
	Search	SearchCmd `cmd:"" help:"Search YouTube videos."`
}

type AuthCmd struct {
	Login	LoginCmd `cmd:"" help:"Login with Google OAuth."`
}

type LoginCmd struct {}

type SearchCmd struct {
	Query		string `arg:"" help:"Search query."`
	MaxResults	int64  `short:"n" default:"5" help:"Maximum results."`
}

func (cmd *LoginCmd) Run() error {
	config, err := auth.LoadConfig("client_secret.json")
	if err != nil {
		return err
	}
	token, err := auth.GetTokenFromWeb(config)
	if err != nil {
		return err
	}
	if err := auth.SaveToken(token); err != nil {
		return err
	}
	color.Green("Login successful! Token saved to token.json")
	return nil
}

func (cmd *SearchCmd) Run() error {
	config, err := auth.LoadConfig("client_secret.json")
	if err != nil {
		return err
	}
	token, err := auth.LoadToken()
	if err != nil {
		return fmt.Errorf("not logged in, run: youtogo auth login")
	}

	ctx := context.Background()
	tokenSource := config.TokenSource(ctx, token)
	client, err := youtube.NewClient(ctx, tokenSource)
	if err != nil {
		return err
	}

	videos, err := client.Search(ctx ,cmd.Query, cmd.MaxResults)
	if err != nil {
		return err
	}

	for i, v := range videos {
		color.Cyan("%d. %s", i+1, v.Title)
		fmt.Printf("   Channel: %s\n", v.Channel)
		fmt.Printf("   https://www.youtube.com/watch?v=%s\n\n", v.ID)
	}
	return nil
}

func main() {
	cli := CLI{}
	ctx := kong.Parse(&cli,
			kong.Name("youtogo"),
			kong.Description("A Youtube CLI tool"),
	)
	if err := ctx.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}