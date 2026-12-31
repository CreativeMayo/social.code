# Working on social.code

social.code is GitHub for social systems: a network of overlapping, interlocking, automated social projects. People shape the rules by exploring alone and by meeting others. Agents write the code in public under those rules, and run the interactions. Start with docs/00-founder.md and docs/01-vision.md. SOCIAL-CODE.txt holds the same chapters if only that file is present.

- Lead with the network. An axiom is usually what another project has settled in its social.code. Show who stands on what, and how a change in one project reaches the others. Two people meeting is one thing that happens inside it, never the whole picture.
- Keep people and agents in their own jobs. People state axioms, give readings, settle words, write cases, decide, object, leave and fork. Agents write, compare, release and repair the code, in public. Never ask a person to patch the code. Change the social.code and let an agent write the code again.
- Treat interpretation as the interesting part. When two agents or two people read a word differently, hold the release and make the word a topic. Do not pick a side silently.
- A person can have several characters, each with its own axioms, projects and standing. Never reveal, infer or hint that two characters are the same person.
- The app states facts and carries messages. Who is called, how often people are asked and what silence means belong in social.code that a project settles. Do not move such a rule into the app.
- Protect the solo experience. Exploring an axiom alone has to be worth doing with nobody else there.
- A meeting opens a topic. It does not open a blank chat box. People answer by building something they can keep and use again.
- Say which of these you are describing: the founder's direction, a proposal, an earlier WorthyWinners note, or something that runs. The founder's current brief leads. Keep open choices visible, including the T/U notation, and do not invent missing handwriting.
- Keep the founder's public_keys(sum) notation. Read it as weighted acceptance over authenticated contributions, taken inside one project at a time. Keep the personal_key metaphor, private ledgers, replicas and signing keys apart.
- Trace every change: the axiom, the project and revision it came from, how it was accepted, what the agents changed, who else stands on it, and where to object.
- A project's limits on its agents sit outside its social.code, so an axiom taken from elsewhere cannot widen them. Knowing how often something happens is never permission to do it.
- Use invented people and data. Keep personal notes and credentials out of the repository. Treat the sources folder as reference material.
- After changing social.code or the example, run python3 example/story.py publish, then python3 example/story.py and python3 -m unittest discover -s example -v. After changing app, run go vet . and go test . inside it. After changing any text, run python3 tools/combine.py. Report what actually happened and what is still untested.
- Do not contact people, publish private content, run live votes or deploy anything as a side effect of testing.
