package main

import (
	"flag"
	"fmt"
	"log"
	"path/filepath"

	seed "dragonforge/db"
)

func main() {
	dir := flag.String("dir", "demo-port", "новый каталог для SQLite и глав")
	flag.Parse()
	if flag.NArg() != 0 {
		log.Fatal("использование: go run ./cmd/seed [-dir каталог]")
	}
	created, err := seed.Install(*dir)
	if err != nil {
		log.Fatal(err)
	}
	if created {
		fmt.Println("Демобаза «Два удара до рассвета» создана.")
	} else {
		fmt.Println("Демобаза уже установлена. Данные не изменены.")
	}
	fmt.Println("DB_PATH =", filepath.Join(*dir, "dragonforge.db"))
	fmt.Println("SCENARIO_DIR =", filepath.Join(*dir, "scenarios"))
}
