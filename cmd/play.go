package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// playCmd represents the play command
var playCmd = &cobra.Command{
	Use:   "play",
	Short: "Play the snake game",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: playSnakeGame,
}

type GameConfig struct {
	width, height, speed  int
	multiplayer, powerups bool
}

func newGameConfig(quick bool, width, height, speed int, multiplayer, powerups bool) *GameConfig {
	if quick {
		return &GameConfig{
			width:       40,
			height:      20,
			speed:       120,
			multiplayer: false,
			powerups:    false,
		}
	}
	return &GameConfig{
		width:       width,
		height:      height,
		speed:       speed,
		multiplayer: multiplayer,
		powerups:    powerups,
	}
}

func validateFlags(cmd *cobra.Command, config *GameConfig) error {
	if cmd.Flags().Changed("quick") && (cmd.Flags().Changed("width") || cmd.Flags().Changed("height") || cmd.Flags().Changed("speed") || cmd.Flags().Changed("multiplayer") || cmd.Flags().Changed("powerups")) {
		return fmt.Errorf("cannot use --quick with other flags, as it overrides them")
	}

	if config.width <= 0 {
		return fmt.Errorf("width must be a positive integer")
	}

	if config.height <= 0 {
		return fmt.Errorf("height must be a positive integer")
	}

	if config.speed <= 0 {
		return fmt.Errorf("speed must be a positive integer")
	}

	return nil
}

func parseFlags(cmd *cobra.Command) (*GameConfig, error) {
	quick, err := cmd.Flags().GetBool("quick")
	if err != nil {
		fmt.Println("Error reading quick flag:", err)
	}

	width, err := cmd.Flags().GetInt("width")
	if err != nil {
		fmt.Println("Error reading width flag:", err)
	}

	height, err := cmd.Flags().GetInt("height")
	if err != nil {
		fmt.Println("Error reading height flag:", err)
	}

	speed, err := cmd.Flags().GetInt("speed")
	if err != nil {
		fmt.Println("Error reading speed flag:", err)
	}

	multiplayer, err := cmd.Flags().GetBool("multiplayer")
	if err != nil {
		fmt.Println("Error reading multiplayer flag:", err)
	}

	powerups, err := cmd.Flags().GetBool("powerups")
	if err != nil {
		fmt.Println("Error reading powerups flag:", err)
	}

	config := newGameConfig(quick, width, height, speed, multiplayer, powerups)
	return config, validateFlags(cmd, config)
}

func playSnakeGame(cmd *cobra.Command, _ []string) {
	_, err := parseFlags(cmd)
	if err != nil {
		fmt.Println("Error validating flags:", err)
		return
	}
	fmt.Println("play snake game called")
}

func init() {
	rootCmd.AddCommand(playCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// playCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// playCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
	playCmd.Flags().BoolP("quick", "q", false, "Enable quick start with default settings")
	playCmd.Flags().IntP("width", "w", 40, "Board width")
	playCmd.Flags().IntP("height", "H", 20, "Board height")
	playCmd.Flags().IntP("speed", "s", 120, "Tick speed in miliseconds")
	playCmd.Flags().BoolP("multiplayer", "m", false, "Enable local multiplayer")
	playCmd.Flags().BoolP("powerups", "p", false, "Enable power ups")
}
