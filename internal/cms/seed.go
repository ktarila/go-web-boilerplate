package cms

// The website a new database starts with: a published home page and a draft
// About page. Change the words here, or in the editor; make db-seed adds
// these only where they are missing.

func home() PageContent {
	return PageContent{
		Title:       "Go boilerplate",
		Description: "A Go web application to clone and build on: accounts, roles, background jobs, a website editor and an example feature.",
		Blocks: []Block{
			{
				Type: "hero",
				Hero: &HeroBlock{
					Eyebrow:   "Go, Postgres and React",
					Heading:   "Start from an application, not an empty folder.",
					Text:      "Accounts, roles, background jobs, email, live updates and this website are already here. Clone it, rename it, and write the part that is yours.",
					Primary:   &SiteLink{Label: "Sign in", Href: "/login"},
					Secondary: &SiteLink{Label: "What is included", Href: "/#included"},
					Visual:    "card",
					Card: &HeroCard{
						Kicker: "First run",
						Title:  "Three commands",
						Badge:  "No global installs",
						Points: []HeroPoint{
							{
								Title: "make setup",
								Text:  "Fetches the tools and starts the database",
							},
							{Title: "make db-seed", Text: "Adds one person for each role"},
							{Title: "make dev", Text: "Runs it all, and reloads as you save"},
						},
					},
				},
			},
			{
				Type: "proof",
				Proof: &ProofBlock{
					Items: []Feature{
						{
							Icon:  "shield",
							Title: "Permissions on every record",
							Text:  "Voters decide, and the buttons follow",
						},
						{
							Icon:  "clock",
							Title: "Jobs that survive a restart",
							Text:  "Saved with the change that asked for them",
						},
						{
							Icon:  "eye",
							Title: "Every change on record",
							Text:  "Who, what and when, kept by the database",
						},
					},
				},
			},
			{
				Type:   "steps",
				Anchor: "how-it-works",
				Steps: &StepsBlock{
					Heading: "One request, start to finish.",
					Text:    "The example feature is a support desk. Follow a ticket through the code and you have seen every part.",
					Items: []HowStep{
						{
							Label: "Route",
							Title: "A route says who may call it",
							Text:  "The table lists each address, the roles let in, and what it takes and returns. The API document is built from it.",
						},
						{
							Label: "Module",
							Title: "A module holds the rules",
							Text:  "It checks the form, asks the voter, and saves the ticket and the job to announce it in one transaction.",
						},
						{
							Label: "Worker",
							Title: "A worker does the rest",
							Text:  "The job tells the agents. If the worker stops halfway, the job is picked up again.",
						},
					},
				},
			},
			{
				Type:   "features",
				Anchor: "included",
				Features: &FeaturesBlock{
					Heading: "What is included",
					Text:    "Each folder has a short README that says what it does and where Symfony keeps the same idea.",
					Items: []Feature{
						{
							Icon:  "users",
							Title: "Accounts and roles",
							Text:  "Sign in, invitations, password links, and acting as another user to see what they see.",
						},
						{
							Icon:  "scale",
							Title: "Voters and validation",
							Text:  "Rules are plain functions, tested without a database.",
						},
						{
							Icon:  "mail",
							Title: "Email and notifications",
							Text:  "Queued in the transaction, sent by the worker, and readable afterwards.",
						},
						{
							Icon:  "file",
							Title: "Website editor",
							Text:  "Pages made of blocks, with drafts, preview and publishing. You are reading one.",
						},
						{
							Icon:  "megaphone",
							Title: "Live updates",
							Text:  "Open pages refresh when something changes, without polling.",
						},
						{
							Icon:  "contrast",
							Title: "One set of colours",
							Text:  "Light and dark, all from one file of tokens.",
						},
					},
				},
			},
			{
				Type: "faq",
				FAQ: &FAQBlock{
					Heading: "Questions",
					Items: []Question{
						{
							Question: "How do I change this page?",
							Answer:   "Sign in as an editor or an admin and open Website. Changes are a draft until you publish them.",
						},
						{
							Question: "How do I remove the example?",
							Answer:   "docs/new-feature.md lists the files that make up the support desk. Delete them when you no longer need it.",
						},
						{
							Question: "Where does the SQL live?",
							Answer:   "In db/queries. sqlc turns each query into a typed Go function.",
						},
					},
				},
			},
			{
				Type: "action",
				Action: &ActionBlock{
					Heading: "Look inside",
					Text:    "Sign in with one of the sample accounts, open a ticket as a member and answer it as an agent.",
					Button:  SiteLink{Label: "Sign in", Href: "/login"},
				},
			},
		},
	}
}

func about() PageContent {
	return PageContent{
		Title:       "About",
		Description: "Who runs this site.",
		Blocks: []Block{
			{
				Type: "callout",
				Callout: &CalloutBlock{
					Tone:  "warning",
					Title: "A draft to complete",
					Text:  "Put your own words here, delete this note and publish.",
				},
			},
			{
				Type: "text",
				Text: &TextBlock{
					HTML: "<h2>Who we are</h2><p>Say what you do, and for whom.</p><h2>Contact</h2><p>Say how people can reach you.</p>",
				},
			},
		},
	}
}

func site() Site {
	return Site{
		Header: []SiteLink{
			{Label: "How it works", Href: "/#how-it-works"},
			{Label: "What is included", Href: "/#included"},
		},
		Footer: []SiteLink{{Label: "Sign in", Href: "/login"}},
		Note:   "Replace this line in the website editor.",
	}
}
