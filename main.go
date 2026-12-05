package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/pprof"
	"syscall"
	"time"
	"yam/ycore"
	"yam/ygame"

	"github.com/rs/xid"
	"github.com/vrecan/death"
)

func MonitorDeath() {
	d := death.NewDeath(syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	d.WaitForDeathWithFunc(func() {
		defer runtime.Goexit()
		defer os.Exit(0)
	})

}
func TestNetwork() {

	nm := ycore.NewNetManager("localhost", "", "5000")
	fmt.Println("Starting server")
	go nm.StartServer()

	fmt.Println("Waiting for server to start up")
	time.Sleep(5 * time.Second)
	fmt.Println("Creating client")
	cli, err := nm.CreateClient()
	if err != nil {
		panic(err)
	}
	scanner := bufio.NewScanner(os.Stdin)
	np := <-cli.In
	id, err := xid.FromBytes(np.Data)
	if err != nil {
		panic(err)

	}
	for scanner.Scan() {
		message := scanner.Text()
		np := ycore.NetPackage{
			TY:     7,
			Sender: id,
			Data:   []byte(message),
		}
		cli.Out <- np
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
}

var cpuprofile = flag.String("cpuprofile", "", "write cpu profile to file")

func main() {
	flag.Parse()
	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err != nil {
			log.Fatal(err)
		}
		pprof.StartCPUProfile(f)
		defer pprof.StopCPUProfile()
	}
	g, err := ygame.NewEngine("Kiwi Island", 1000, 600)
	if err != nil {
		log.Panicf("Error creating game: %v", err)
	}
	go MonitorDeath()
	fmt.Println("Game created successfully!")
	g.SetApplication(&ygame.TestApplication{})
	g.Run()

}
