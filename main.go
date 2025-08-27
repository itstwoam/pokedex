package main

import (
	"github.com/chzyer/readline"
	"reflect"
	"math/rand"
	"sort"
	"errors"
	"sync"
	"fmt"
	"strings"
	"bufio"
	"os"
	"github.com/itstwoam/pokedex/pkg/models"
	"github.com/itstwoam/pokedex/pkg/utils"
	"github.com/itstwoam/pokedex/pkg/pokecache"
	"github.com/itstwoam/pokedex/pkg/pokemon"
	"time"
)

type config struct {
	Prev string
	Next string
}

type cliCommand struct {
	Name string
	Description string
	Callback func(*config, *pokecache.Cache, []string) error
}
var defaultDuration = "10m"
var commands map[string]cliCommand
var mapNav config
var spacer string
var cache *pokecache.Cache
var baseLocation string
var currentLocation models.LocationArea
var box map[string]pokemon.Pokemon
//var location map[string]models.LocationArea

func main(){
	rl, err := readline.NewEx(&readline.Config{
		Prompt:  "Pokedex >",
		HistoryFile: "/tmp/cli.history",
		InterruptPrompt: "^C",
		EOFPrompt: "exit",
	})
	if err != nil {
		panic(err)
	}
	defer rl.Close()
	for {
		line, err := rl.Readline()
		if err != nil {
			break
		}

		input := cleanInput(line)
		if len(input) == 0{
			continue
		}

		comm, exist := commands[input[0]]
		if exist {
			err := comm.Callback(&mapNav, cache, input)
			if err != nil{
				fmt.Printf("Error: %v from command: %s\n", err, input[0])
			}
		}else{
			fmt.Printf("Unknown command %s\n",input[0])
		}
	}
}

func omain(){
	const pName = "Pokedex"
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print(pName+" >")
		if !scanner.Scan(){
			break
		}
		input := cleanInput(scanner.Text())
		if len(input) > 0{
			comm, exist := commands[input[0]]
			if exist {
				err := comm.Callback(&mapNav, cache, input)
				if err != nil{
					fmt.Printf("Error: %v from command: %s\n", err, input[0])
				}
			}else{
				fmt.Printf("Unknown command %s\n",input[0])
			}
		}
	}
}

func init() {
	var _ = pokemon.Pokemon{}
	commands = map[string]cliCommand{
		"exit": {
			Name:	"exit",
			Description: "Exit the Pokedex",
			Callback: commandExit,
		},
		"help": {
			Name:	"help",
			Description: "Displays this information!",
			Callback: commandHelp,
		},
		"map": {
			Name:	"map",
			Description:	"Displays the next 20 locations",
			Callback:commandMap,
		},
		"mapb": {
			Name:	"mapb",
			Description:	"Displays the previous 20 locations",
			Callback:commandMapB,
		},
		"explore": {
			Name: "explore",
			Description:	"Get a list of all the pokemon in the area",
			Callback:commandExplore,
		},
		"catch": {
			Name: "catch",
			Description:	"Attempt to catch a pokemon",
			Callback:commandCatch,
		},
		"inspect": {
			Name: "inspect",
			Description:	"Inspect a caght pokemon",
			Callback:commandInspect,
		},
		"pokedex": {
			Name: "pokedex",
			Description:	"Take a look at caught pokemon",
			Callback:commandPokedex,
		},
	}
	baseLocation = "https://pokeapi.co/api/v2/location-area/"
	currentLocation = models.LocationArea{}
	mapNav = config {
		Prev: "",
		Next: baseLocation,
	}
	spacer = "----------------------"
	var err error
	cache, err = newCache(defaultDuration)
	if err != nil{
		fmt.Println("fatal error during cache instantiation, exiting.")
		os.Exit(1)
	}
	go pokecache.ReapLoop(cache)
	box = make(map[string]pokemon.Pokemon)
	_ = cache.Interval
}

func newCache(defaultDuration string) (*pokecache.Cache, error){
	interval, err := time.ParseDuration(defaultDuration)
	if err != nil{
		return nil, fmt.Errorf("invalid duration: %w", err)
	}
	return &pokecache.Cache{
		Mu: sync.Mutex{},
		Interval: interval,
		Entries: make(map[string]pokecache.Entry),
	}, nil
}

func cleanInput(text string) []string{
	parts := strings.Fields(text)
	for i := range parts {
		parts[i] = strings.Trim(parts[i], " ")
		parts[i] = strings.ToLower(parts[i])
	}
	return parts
}

func commandExit(_ *config, _ *pokecache.Cache, _ []string) error{
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(_ *config, _ *pokecache.Cache, _ []string) error {
	fmt.Println(spacer)
	fmt.Println("Welcome to the Pokedex!\nUsage:")
	fmt.Println("")
	keys := make([]string, 0, len(commands))
	for k := range commands {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		cmd := commands[k]
		fmt.Println(cmd.Name+": "+cmd.Description)
	}
	return nil
}

func commandMap(mapNav *config, cache *pokecache.Cache, _ []string) error {
	if mapNav.Next == ""{
		fmt.Println("End of listing")
		return nil
	}
	baseLocation = mapNav.Next
	nextMap, err := utils.GetJSON[models.LocationArea](mapNav.Next, cache)
	if err != nil{
		return err
	}
	currentLocation = *nextMap
	mapNav.Next = nextMap.Next
	mapNav.Prev = nextMap.Previous
	fmt.Println(spacer)
	for i := range nextMap.Results{
		fmt.Println(nextMap.Results[i].Name)
	}
	return nil
}

func commandMapB(mapNav *config, cache *pokecache.Cache, _ []string) error {
	_ = cache
	if mapNav.Prev == ""{
		fmt.Println("End of listing")
		return nil
	}
	baseLocation = mapNav.Prev
	nextMap, err := utils.GetJSON[models.LocationArea](mapNav.Prev, cache)
	if err != nil{
		return err
	}
	currentLocation = *nextMap
	mapNav.Next = nextMap.Next
	mapNav.Prev = nextMap.Previous
	fmt.Println(spacer)
	for i := range nextMap.Results{
		fmt.Println(nextMap.Results[i].Name)
	}
	return nil
}	

func verifyInput(input []string) string{
	if len(input) <= 1{
		return "No input given"
	}
	//Is the second word populated?
	if len(input[1]) <= 1{
		return "Invalid secondary input"
	}
	return ""
}
func commandExplore(mapNav *config, cache *pokecache.Cache, input []string) error{
	selLocation := verifyInput(input)
	if selLocation != ""{
		return errors.New(selLocation)
	}
	selLocation = input[1]
	area, err:= utils.GetJSON[models.Location](baseLocation+selLocation, cache)
	if err != nil{
		fmt.Printf("command %s %s failed", input[0], input[1])
		return err
	}
	fmt.Println(spacer)
	if len(area.PokemonEncounters) > 0 {
		fmt.Println("These are the pokemon present:")
		for i := range area.PokemonEncounters {
			fmt.Println(area.PokemonEncounters[i].Pokemon.Name)
		}
	}else{
		fmt.Println("No pokemon to find here.")
	}
	return nil	
}

func commandCatch(_ *config, cache *pokecache.Cache, input []string) error{
	selPokemon := verifyInput(input)
	if selPokemon != ""{
		return errors.New(selPokemon)
	}

	selPokemon ="https://pokeapi.co/api/v2/pokemon/" + input[1]
	newPoke, err := utils.GetJSON[pokemon.Pokemon](selPokemon, cache)
	fmt.Println(spacer)
	if err != nil {
		return errors.New("pokemon not found")
	}
	fmt.Println("Throwing a Pokeball at "+ newPoke.Name+"...")
	rand.Seed(time.Now().UnixNano())
	n := rand.Intn(101)
	if n < 60{
		fmt.Println("You caught "+ newPoke.Name+"!")
		//add it to the box
		_, exists := box[newPoke.Name]
		if !exists{
			box[newPoke.Name] = *newPoke
		}else{
			fmt.Println("You already have a "+newPoke.Name)
		}
	}else{
		fmt.Println("Failed to catch "+newPoke.Name)
	}
	return nil
}

func commandInspect(_ *config, _ *pokecache.Cache, input []string) error{
	insPokemon := verifyInput(input)
	if insPokemon != ""{
		return errors.New(insPokemon)
	}

	insPokemon = input[1]
	poke, exists := box[insPokemon]
	fmt.Println(spacer)
	if !exists{
		fmt.Println("You have not caught this pokemon yet!")
		return nil
	}
	//Print out stats
	fmt.Println("Inspecting")
	poke.ListStats()
	return nil
}

func commandPokedex(_ *config, _ *pokecache.Cache, input []string) error{
	fmt.Println(spacer)
	if len(box) < 1 {
		fmt.Println("There are no Pokemon in your pokedex.")
		return nil
	}
	fmt.Println("Your Pokedex")
	for k, _ := range box{
		fmt.Println("  - "+k)
	}
	return nil
}
func printFields(v interface{}, spacer string) {
	val := reflect.ValueOf(v)
	typ := reflect.TypeOf(v)

	// Dereference pointers
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
		typ = typ.Elem()
	}

	// Only handle structs
	if val.Kind() != reflect.Struct {
		fmt.Printf("%s%v\n", spacer, val.Interface())
		return
	}

	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		value := val.Field(i)

		// Skip unexported fields
		if !value.CanInterface() {
			continue
		}

		fmt.Printf("%s%s: ", spacer, field.Name)

		// Recurse into nested structs
		if value.Kind() == reflect.Struct {
			fmt.Println()
			printFields(value.Interface(), spacer+"    ")
		} else {
			fmt.Printf("%v\n", value.Interface())
		}
	}
}
