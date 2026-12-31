package main

// The network from above, as one page that needs nothing else. It holds only
// what is public already, and leaves out who passed as a witness.

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const overviewPage = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>social.code network</title>
<meta name="claude:search" content="A map of a social.code network. Each coloured circle is a social project, and the small circles on its rim are the rules it takes from other projects. Drag the date or press play to watch it grow, and press a project to read its rules, the arguments about them and the code its agents wrote.">
<style>%s
:root{color-scheme:light}.top{padding:26px max(3vw,16px) 0;max-width:1100px}.top h1{margin:0 0 8px}</style>
</head>
<body>
<div class="top"><h1>What stands on what</h1>
<p>Each big circle is a social project. The small circles on its rim are rules it takes from another project, in that project’s colour. A pale line means a newer revision exists. Press a project to read its rules, the arguments and the code its agents wrote.</p>
<p class="soft">The people in the opening record are invented and were played by AI models.</p></div>
<main id="page"></main>
<div id="drawer" hidden></div>
<script type="application/json" id="public">%s</script>
<script>%s</script>
<script>
{
  const pub = JSON.parse(document.getElementById("public").textContent), drawer = document.getElementById("drawer");
  const shut = () => { drawer.hidden = true; };
  networkPage(document.getElementById("page"), pub, n => {
    drawer.replaceChildren(h("button", { class: "shut plain", onclick: shut }, "Close"), ...projectView(pub, n).flat(9).filter(Boolean));
    drawer.hidden = false; drawer.scrollTop = 0; drawer.querySelector("button").focus();
  });
  addEventListener("keydown", e => e.key === "Escape" && shut());
}
</script>
</body>
</html>
`

func (n *Node) overview(path string) error {
	pub := n.public()
	for _, p := range pub.Network.Projects {
		for _, h := range p.Hearings {
			kept := []*Seat{}
			for _, s := range h.Seats {
				if s.Choice != "pass" && s.Choice != "" {
					kept = append(kept, s)
				}
			}
			h.Seats = kept
		}
	}
	read := func(name string) string { return string(must(ui.ReadFile("ui/" + name))) }
	css := strings.Replace(read("style.css"), "url(gabarito.woff2)", "url(data:font/woff2;base64,"+base64.StdEncoding.EncodeToString([]byte(read("gabarito.woff2")))+")", 1)
	// json.Marshal writes < as \u003c, so nothing anybody wrote can end the script early.
	return os.WriteFile(path, []byte(fmt.Sprintf(overviewPage, css, must(json.Marshal(pub)), read("map.js"))), 0o644)
}

// record writes every accepted revision, and the code each agent wrote for it,
// as ordinary files, so that it can be read in a repository.
func (n *Node) record(dir string) error {
	net := n.network()
	date := func(ms int64) string { return time.UnixMilli(ms).UTC().Format("2 January 2006") }
	index := "# Projects\n\nWritten by `social record`. Change a rule in the app, not here.\n\n| Project | What it is for | Running | Stands on |\n| --- | --- | --- | --- |\n"
	for _, name := range net.Order {
		p := net.Projects[name]
		at := filepath.Join(dir, name)
		if err := os.MkdirAll(at, 0o755); err != nil {
			return err
		}
		ran, on := "nothing yet", []string{}
		if rev := p.running(net.Now); rev != nil {
			ran = fmt.Sprintf("revision %d", rev.N)
		}
		for _, a := range p.current().Reading.Axioms {
			if a.Project != "" {
				on = append(on, fmt.Sprintf("[%s](%s) r%d", net.Projects[a.Project].Title, a.Project, a.Revision))
			}
		}
		index += fmt.Sprintf("| [%s](%s) | %s | %s | %s |\n", p.Title, name, p.About, ran, strings.Join(on, ", "))
		page := fmt.Sprintf("# %s\n\n%s\n\nStarted by %s on %s.\n", p.Title, p.About, net.name(p.Founder), date(p.At))
		for _, r := range p.Revisions {
			file := fmt.Sprintf("r%d.social.code", r.N)
			if err := os.WriteFile(filepath.Join(at, file), []byte(strings.TrimSpace(r.Text)+"\n"), 0o644); err != nil {
				return err
			}
			page += fmt.Sprintf("\n## [Revision %d](%s), %s\n\n%s\n", r.N, file, date(r.At), strings.TrimSpace(r.Why))
			for _, prop := range p.Proposals {
				if prop.ID == r.Proposal && prop.ID != "" {
					said := []string{}
					for _, id := range net.voting(prop) {
						b := prop.Ballots[id]
						said = append(said, strings.TrimSpace(fmt.Sprintf("- %s, %s. %s", net.name(id), b.Choice, b.Reason)))
					}
					page += fmt.Sprintf("\nProposed by %s.\n\n%s\n", net.name(prop.By), strings.Join(said, "\n"))
				}
			}
			works := r.Works
			if r.Out != nil {
				works = r.Out // what was released, not a later try
			}
			for i, a := range p.Agents {
				w := works[a]
				if w == nil {
					continue
				}
				code := fmt.Sprintf("r%d.%s.js", r.N, strings.ReplaceAll(strings.ToLower(net.name(a)), " ", "-"))
				if err := os.WriteFile(filepath.Join(at, code), []byte(strings.TrimSpace(w.Code)+"\n"), 0o644); err != nil {
					return err
				}
				what := "checked it by writing it separately"
				if i == 0 {
					what = "wrote the version that runs"
				}
				page += fmt.Sprintf("\n%s (%s) %s: [%s](%s). %s\n", net.name(a), w.Model, what, code, code, w.Note)
			}
			if r.State == "waiting" {
				for _, x := range r.Reasons {
					page += fmt.Sprintf("\n**Not released.** %s\n", x.Says)
				}
			}
		}
		for _, h := range p.Hearings {
			page += fmt.Sprintf("\n## A dispute about “%s”, %s\n\n%s\n", spaced(h.Rule), date(h.At), h.Says)
			if h.By == nil {
				page += "\nNo rule running here calls anyone, so nobody was asked.\n"
				continue
			}
			page += fmt.Sprintf("\nWitnesses called by “%s” from %s r%d, run by %s.\n", spaced(h.By.Rule), h.By.Project, h.By.Revision, h.RunBy)
			for _, s := range h.Seats {
				if s.Choice != "" && s.Choice != "pass" {
					page += fmt.Sprintf("\n- %s: %s. %s\n", net.name(s.Who), s.Choice, s.Says)
				}
			}
		}
		if err := os.WriteFile(filepath.Join(at, "README.md"), []byte(page), 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(dir, "README.md"), []byte(index), 0o644)
}

func (n *Network) voting(prop *Proposal) []string {
	ids := []string{}
	for id := range prop.Ballots {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return prop.Ballots[ids[i]].At < prop.Ballots[ids[j]].At })
	return ids
}
