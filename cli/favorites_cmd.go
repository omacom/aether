package cli

import (
	"fmt"
	"os"

	"aether/internal/favorites"
)

func runListFavorites(args []string) int {
	jsonOut, _ := stripJSON(args)

	all, err := favorites.New().List()
	if err != nil {
		return printFailure(jsonOut, err)
	}

	if jsonOut {
		return printJSON(map[string]interface{}{
			"favorites": all,
			"count":     len(all),
		})
	}

	if len(all) == 0 {
		fmt.Println("No favorites.")
		return 0
	}

	fmt.Printf("Favorites (%d):\n", len(all))
	for _, fav := range all {
		fmt.Printf("  [%s] %s\n", fav.Type, plainName(fav.Path))
	}
	return 0
}

func runToggleFavorite(args []string) int {
	jsonOut, args := stripJSON(args)
	favType, args := parseFlag(args, "--type")
	if favType == "" {
		favType = "local"
	}

	if len(args) == 0 {
		msg := "Usage: aether --toggle-favorite <path> [--type local|wallhaven]"
		if jsonOut {
			return printErrorJSON(msg)
		}
		fmt.Fprintln(os.Stderr, msg)
		return 1
	}

	path := expandHome(args[0])
	svc := favorites.New()
	isFav, err := svc.Toggle(path, favType, nil)
	if err != nil {
		return printFailure(jsonOut, err)
	}

	if jsonOut {
		return printJSON(map[string]interface{}{
			"path":        path,
			"is_favorite": isFav,
		})
	}

	if isFav {
		fmt.Printf("Added to favorites: %s\n", plainName(path))
	} else {
		fmt.Printf("Removed from favorites: %s\n", plainName(path))
	}
	return 0
}

func runIsFavorite(args []string) int {
	jsonOut, args := stripJSON(args)
	if len(args) == 0 {
		msg := "Usage: aether --is-favorite <path>"
		if jsonOut {
			return printErrorJSON(msg)
		}
		fmt.Fprintln(os.Stderr, msg)
		return 1
	}

	path := expandHome(args[0])
	svc := favorites.New()
	if err := svc.Load(); err != nil {
		return printFailure(jsonOut, err)
	}
	isFav := svc.IsFavorite(path)

	if jsonOut {
		return printJSON(map[string]interface{}{
			"path":        path,
			"is_favorite": isFav,
		})
	}

	if isFav {
		fmt.Printf("%s is a favorite\n", plainName(path))
	} else {
		fmt.Printf("%s is not a favorite\n", plainName(path))
	}
	return 0
}
