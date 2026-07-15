package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"image/color"
	"os"
	"strconv"
	"strings"

	"github.com/orkuhh/layer/internal/hidkb"
	"github.com/orkuhh/layer/internal/ui"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "list", "probe", "lighting", "off", "profile", "tft-solid", "help", "-h", "--help":
			if err := runCLI(os.Args[1:]); err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				os.Exit(1)
			}
			return
		}
	}
	hideConsole()
	if err := ui.Run(); err != nil {
		os.Exit(1)
	}
}

func runCLI(args []string) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		printHelp()
		return nil
	}
	switch args[0] {
	case "list":
		infos, err := hidkb.List()
		if err != nil {
			return err
		}
		if len(infos) == 0 {
			fmt.Println("no Onionite interfaces found")
			return nil
		}
		for _, i := range infos {
			fmt.Printf("VID=%04X PID=%04X usage=%04X/%04X iface=%d %q\n  %s\n",
				i.VendorID, i.ProductID, i.UsagePage, i.Usage, i.InterfaceNbr, i.Product, i.Path)
		}
		return nil
	case "probe":
		dev, err := hidkb.OpenControl()
		if err != nil {
			return err
		}
		defer dev.Close()
		fmt.Println("opened", dev.Path())
		if err := dev.ReadCommand(); err != nil {
			fmt.Println("cmd16:", err)
		}
		return dev.ProbeSolid()
	case "off":
		dev, err := hidkb.OpenControl()
		if err != nil {
			return err
		}
		defer dev.Close()
		return dev.SetOff()
	case "lighting":
		fs := flag.NewFlagSet("lighting", flag.ExitOnError)
		mode := fs.String("mode", "solid", "effect slug")
		hexColor := fs.String("color", "FF3C28", "RRGGBB")
		bri := fs.Int("bri", 100, "brightness 0-100")
		rate := fs.Int("rate", 100, "speed 0-100")
		_ = fs.Parse(args[1:])
		r, g, b, err := parseRGB(*hexColor)
		if err != nil {
			return err
		}
		effID := 8
		for _, e := range hidkb.OnioniteEffects() {
			if e.Slug == *mode {
				effID = e.EffectID
				break
			}
		}
		dev, err := hidkb.OpenControl()
		if err != nil {
			return err
		}
		defer dev.Close()
		return dev.ApplyLighting(hidkb.Lighting{
			EffectID: effID, Brightness: *bri, Rate: *rate, Color: [3]byte{r, g, b},
		})
	case "profile":
		if len(args) < 2 {
			return fmt.Errorf("usage: layer profile <0|1|2>")
		}
		n, err := strconv.Atoi(args[1])
		if err != nil {
			return err
		}
		dev, err := hidkb.OpenControl()
		if err != nil {
			return err
		}
		defer dev.Close()
		return dev.ChangeProfile(hidkb.ProfileIndex(n))
	case "tft-solid":
		dev, err := hidkb.OpenControl()
		if err != nil {
			return err
		}
		defer dev.Close()
		frame := hidkb.SolidTFT(color.RGBA{R: 255, G: 80, B: 40, A: 255})
		return dev.ApplyTFTFrame(0, frame)
	default:
		printHelp()
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func parseRGB(s string) (byte, byte, byte, error) {
	s = strings.TrimPrefix(strings.ToLower(s), "#")
	if len(s) != 6 {
		return 0, 0, 0, fmt.Errorf("color must be RRGGBB")
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return 0, 0, 0, err
	}
	return b[0], b[1], b[2], nil
}

func printHelp() {
	fmt.Println(`layer — Dark Project Onionite WL controller (early development)

Usage:
  layer                  launch Gio UI
  layer list             list HID interfaces
  layer probe            open control iface + solid red
  layer lighting [flags] set lighting (-mode -color -bri -rate)
  layer off              turn LEDs off
  layer profile <0-2>    switch hardware profile
  layer tft-solid        upload solid TFT frame (best-effort)
  layer help`)
}
