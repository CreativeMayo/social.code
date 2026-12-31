# The social.code app

One program. Opened with nothing after it, it is one person's way into the network. It keeps their keys and private ledger, holds a copy of everything public, runs their projects' code and asks them questions. The same program can be a server, which is a machine that is always on, holds no keys and has nobody living in it.

## Open it

On Windows, double-click `social.exe`. A page opens in your browser at an address only your computer can reach. Close the black window to shut it. The file is not signed by a known publisher, so Windows will probably warn you the first time.

To build it yourself you need Go 1.27:

```sh
cd app
go test .
go build -o social .                                      # this computer
GOOS=windows GOARCH=amd64 go build -o social.exe .        # Windows
```

It opens with the invented friends' public record in it, so there is a network to walk around in. `-empty` starts with nothing.

| Page | What it is for |
| --- | --- |
| Today | One question at a time, and the buttons that your projects' own rules put there |
| Workshop | Build a rule out of parts on a floor, send something down the belt and watch what it does. Private until you propose it. |
| Network | Who stands on what, how it grew, the arguments, and the code the agents wrote |
| Yourself | What you hold to be true, in your words, kept on your machine |

## Other ways to use it

```sh
social server -listen :7700                       # help machines find each other and catch up
social -server http://ADDRESS:7700                # use that server
social -pocket :7790                              # answer questions from a phone on the same network
social talk                                       # the same questions as plain spoken turns
social look third-chair                           # read a project as text
social overview network.html                      # the whole network as one page
social record projects                            # every rule and all the agents' code as files
```

## What lives where

| Thing | Where | Who can read it |
| --- | --- | --- |
| Rules, votes, objections, agents' code | A signed, chained log for each character, copied to every machine | Anyone |
| A report such as "I'm out tonight" | A sealed letter to the people the rule names, thrown away when it expires | Those people. A server can see which keys a letter is for. |
| Values and private drafts | An encrypted ledger on your machine | You |
| Signing keys | A file on your machine, not protected by a password | Anyone who can read your files |

It is inspired by a blockchain without being one. Every statement names the one before it and is signed, so nobody can change an old one unnoticed. There is no mining, no coin and no single agreed order beyond the times people wrote down.

## Agents

Every project has two agents. Each writes JavaScript from the social.code without seeing the other's. Both programs run on the same trials and on the cases people wrote. If they do different things, nothing is released and the last version keeps running. The code runs in a sandbox with no network, files or clock, and can only take the actions that the project allows. That list sits outside the social.code.

A machine whose person founded a project runs its agents. With `ANTHROPIC_API_KEY` set they are Claude Haiku. Without it a small predictable stand-in writes the code, and says that it is a stand-in.

## What the app does not decide

The app has no rule for who hears a dispute. It notices that one exists and states plain public facts about it: who the members are, who is a party, who has been called and when. Whether anyone is called, who, and what happens if they say nothing is social.code that a project settles or takes from another project. See [chapter 08](../docs/08-friends.md).

Three things are fixed here and would be better in social.code one day: which events count as a dispute, that an agent gets one repair before people are asked, and that the gentlest setting wins when two of your projects disagree about how often you may be asked something.

## Not safe for real use yet

- A statement can carry an old date, and history is worked out from dates. A dishonest machine could use that.
- One person with two characters can have two votes if both are vouched for.
- The page and the signed log do not match on one point. The page never says who passed as a witness. The log would show it to someone who digs.
- The server has no protection against being flooded. The phone page travels unencrypted over your own network.
- Machines reach each other directly on one computer or one local network. Across the internet they need a server.
- The Windows file was built on Linux and has not been run on Windows. The agents' route through the Claude API has not been run either: in the simulation the same instructions went to Claude Haiku by hand.
