package main

// social is one person's way into the network. Run it with nothing after it to
// open the app. The same program can be a server, which is only a machine that
// is always on and has nobody living in it.

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed seed.jsonl
var seed []byte

const usage = `social                         open the app
social server -listen :7700    help machines find each other and catch up
social look [PROJECT]          print what is going on
social do '{"do": ...}'        do one thing, as the app would
social overview [FILE]         write the whole network as one page to open anywhere
social record [FOLDER]         write every rule and all the agents' code as files
social talk                    be asked one thing at a time, in words

Flags, before or after: `

func main() {
	mode := ""
	args := os.Args[1:]
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		mode, args = args[0], args[1:]
	}
	dir, _ := os.UserConfigDir()
	f := flag.NewFlagSet("social", flag.ExitOnError)
	home := f.String("home", filepath.Join(dir, "social.code"), "where this machine keeps its things")
	server := f.String("server", "", "address of a server to catch up with")
	listen := f.String("listen", "", "let other machines reach this one here, such as :7701")
	reach := f.String("reach", "", "the address others use for -listen, such as http://192.168.0.5:7701")
	port := f.String("port", "0", "port for the app on this machine")
	quiet := f.Bool("quiet", false, "do not open a browser")
	empty := f.Bool("empty", false, "start without the friends' public record")
	clock := f.String("clock", "", "file with milliseconds to add to the clock, for simulations")
	every := f.Duration("every", 5*time.Second, "how often to swap copies")
	pocket := f.String("pocket", "", "let a phone or a small device ask you questions here, such as :7790")
	noAgents := f.Bool("no-agents", false, "do not let this machine's agents work by themselves")
	as := f.String("as", "", "which character")
	f.Usage = func() { fmt.Fprint(os.Stderr, usage); f.PrintDefaults() }
	f.Parse(args)
	switch mode {
	case "look", "do":
		if err := ask(*home, mode, *as, f.Args()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	case "talk":
		if err := chat(*home, *as); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	case "overview", "record":
		n, err := openNode(*home)
		if err == nil {
			if n.clock = *clock; !*empty && len(n.store.Have()) == 0 {
				n.plant(seed)
			}
			write, file := n.overview, "social-code-network.html"
			if mode == "record" {
				write, file = n.record, "projects"
			}
			if f.NArg() > 0 {
				file = f.Arg(0)
			}
			if err = write(file); err == nil {
				fmt.Println("Wrote", file)
			}
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	case "", "server":
	default:
		f.Usage()
		os.Exit(2)
	}
	if mode == "" && *port == "0" {
		if addr := running(*home); addr != "" {
			fmt.Println("Already open at", addr)
			openBrowser(addr)
			return
		}
	}
	n, err := openNode(*home)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	n.clock = *clock
	if *server != "" {
		n.config.Server = *server
	}
	if mode == "server" && *listen == "" {
		*listen = ":7700"
	}
	if *listen != "" {
		l, err := net.Listen("tcp", *listen)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if n.addr = *reach; n.addr == "" && mode != "server" {
			n.addr = "http://127.0.0.1:" + fmt.Sprint(l.Addr().(*net.TCPAddr).Port)
		}
		outside := http.NewServeMux()
		outside.HandleFunc("/swap", n.serveSwap)
		s := &http.Server{Handler: outside, ReadTimeout: time.Minute, WriteTimeout: time.Minute}
		if mode == "server" {
			fmt.Println("Server on", l.Addr(), "- it holds copies of public statements and sealed letters, and no keys.")
			go func() {
				for range time.Tick(time.Minute) {
					n.store.Bin(n.now())
				}
			}()
			fmt.Fprintln(os.Stderr, s.Serve(l))
			os.Exit(1)
		}
		go s.Serve(l)
	}
	if *pocket != "" && mode == "" {
		key, err := n.pocketKey()
		l, lerr := net.Listen("tcp", *pocket)
		if err = errors.Join(err, lerr); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		_, port, _ := net.SplitHostPort(l.Addr().String())
		fmt.Printf("For your phone, on the same network: http://THIS-COMPUTER:%s/%s/\nAnyone with that address can answer as you, so keep it to yourself.\n", port, key)
		go http.Serve(l, n.pocket(key, *as))
	}
	if !*empty && len(n.store.Have()) == 0 {
		n.plant(seed)
	}
	l, err := net.Listen("tcp", "127.0.0.1:"+*port)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	addr := "http://" + l.Addr().String()
	writeFile(filepath.Join(*home, "address"), []byte(addr))
	go n.keepSwapping(*every)
	if !*noAgents {
		go n.runAgents(context.Background())
	}
	fmt.Println("social.code is open at", addr)
	fmt.Println("Close this window to shut it. Your things are in", *home)
	if !*quiet {
		openBrowser(addr)
	}
	fmt.Fprintln(os.Stderr, http.Serve(l, n.app()))
	os.Exit(1)
}

func (n *Node) plant(seed []byte) {
	var es []*Event
	scan := bufio.NewScanner(bytes.NewReader(seed))
	scan.Buffer(nil, 4*maxBody)
	for scan.Scan() {
		var e Event
		if json.Unmarshal(scan.Bytes(), &e) == nil {
			es = append(es, &e)
		}
	}
	n.store.Add(es...)
}

func running(home string) string {
	raw, err := os.ReadFile(filepath.Join(home, "address"))
	if err != nil {
		return ""
	}
	c := http.Client{Timeout: time.Second}
	resp, err := c.Get(string(raw) + "/api/alive")
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 100))
	if string(body) != "social.code" {
		return ""
	}
	return string(raw)
}

func ask(home, mode, as string, rest []string) error {
	addr := running(home)
	if addr == "" {
		return fmt.Errorf("the app is not open for %s", home)
	}
	var req *http.Request
	if mode == "look" {
		req, _ = http.NewRequest("GET", addr+"/api/look", nil)
		q := req.URL.Query()
		q.Set("as", as)
		q.Set("project", strings.Join(rest, ""))
		req.URL.RawQuery = q.Encode()
	} else {
		body := strings.Join(rest, " ")
		if body == "" || body == "-" {
			raw, _ := io.ReadAll(os.Stdin)
			body = string(raw)
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(body), &m); err != nil {
			return fmt.Errorf("that is not JSON: %v", err)
		}
		if as != "" {
			m["as"] = as
		}
		req, _ = http.NewRequest("POST", addr+"/api/do", bytes.NewReader(must(json.Marshal(m))))
		req.Header.Set("X-Social", "1")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return fmt.Errorf("%s", bytes.TrimSpace(out))
	}
	var tried struct {
		Aloud []Spoken
		Steps []string
		Holds []string
	}
	if json.Unmarshal(out, &tried) == nil && tried.Aloud != nil {
		for _, x := range tried.Aloud {
			fmt.Printf("%s: %s\n", x.Name, x.Says)
		}
		if len(tried.Holds) > 0 {
			fmt.Printf("\nNo model read these sentences here. To try both ways, put them in \"facts\" as true or false:\n  %s\n", strings.Join(tried.Holds, "\n  "))
		}
		if tried.Steps != nil {
			fmt.Printf("\nThe agents would:\n  %s\n", strings.Join(tried.Steps, "\n  "))
		}
		return nil
	}
	fmt.Println(string(bytes.TrimSpace(out)))
	return nil
}

func openBrowser(addr string) {
	switch runtime.GOOS {
	case "windows":
		exec.Command("rundll32", "url.dll,FileProtocolHandler", addr).Start()
	case "darwin":
		exec.Command("open", addr).Start()
	default:
		exec.Command("xdg-open", addr).Start()
	}
}

// chat is the questions as a conversation, the way a voice would hold it.
func chat(home, as string) error {
	addr := running(home)
	if addr == "" {
		return fmt.Errorf("the app is not open for %s", home)
	}
	in := bufio.NewScanner(os.Stdin)
	heard, id := "", ""
	for {
		req, _ := http.NewRequest("POST", addr+"/api/do", bytes.NewReader(must(json.Marshal(map[string]any{"do": "talk", "as": as, "id": id, "heard": heard}))))
		req.Header.Set("X-Social", "1")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 {
			return fmt.Errorf("%s", bytes.TrimSpace(body))
		}
		var t Turn
		json.Unmarshal(body, &t)
		fmt.Println(t.Say)
		if t.Done {
			return nil
		}
		fmt.Print("> ")
		if !in.Scan() {
			return nil
		}
		heard, id = in.Text(), t.ID
	}
}
