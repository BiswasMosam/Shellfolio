package main

// Everything a visitor can read, in one place. The curl résumé, the SSH app
// and the no-terminal fallback all render from these values, so a change here
// shows up everywhere at once.
//
// Two lists on purpose. resumeWork mirrors the one page B/W résumé (the source
// of truth for the résumé). portfolio mirrors the work list on the homepage.
// Keep each one in step with the page it copies, and keep the numbers honest.

const (
	name     = "Mosam Biswas"
	role     = "Software engineer · AI / ML · Full-stack"
	degree   = "B.Tech AI & DS · Class of 2026"
	place    = "Navi Mumbai, India"
	status   = "Open to full-time roles & internships"
	email    = "mosambiswas999@gmail.com"
	site     = "https://www.mosambiswas.com"
	github   = "https://github.com/BiswasMosam"
	linkedin = "https://linkedin.com/in/mosambiswas"
	pdf      = "https://www.mosambiswas.com/MosamBiswasResume.pdf"
)

const summary = "A 2026 B.Tech AI & Data Science graduate who builds AI systems and ships " +
	"them as tested software: a fully on-device voice assistant, an LLM-agent platform " +
	"that usability-tests apps, an AI form-filling Chrome extension, and offline apps " +
	"for two real businesses."

type job struct {
	Role, Company, When, Where string
	Points                     []string
}

var experience = []job{{
	Role:    "Software Developer Intern",
	Company: "Sedna Technologies",
	When:    "Jan / Mar 2026",
	Where:   "Mumbai",
	Points: []string{
		"Shipped work across 4 client projects, working directly with clients to gather requirements and resolve issues.",
		"Designed and built a client-facing dashboard solo with Angular, Flask and MySQL over REST APIs, owning it from requirements to handover (later submitted as my B.Tech dissertation).",
	},
}}

type project struct {
	Name    string
	Tagline string // one line, what it is
	Year    string
	Stack   string
	Stat    string // the big number on the homepage preview card
	StatFor string // what the number means
	About   string // a short paragraph for the detail view
	URL     string
	Badge   string // "Live" or "Install" when there is something to use, not just read
}

var resumeWork = []project{
	{Name: "AMINAL", Year: "2026", Stack: "Python · Whisper · Ollama", URL: github + "/Aminal-Public",
		About: "Local-first voice assistant for Windows: speech, LLM intent, vision and text-to-speech fully on-device. 115K+ lines of Python, 250+ commands, 3,900+ tests."},
	{Name: "Locals", Year: "2026", Stack: "Python · Ollama · Agents", URL: site + "/Locals/",
		About: "A town of AI users that test web and Android apps the way real people do: 114 locals from 9 job families, human limits enforced in code, not the prompt. They stumble where people did in 4 of 8 published usability experiments, on a 4B local model."},
	{Name: "Fill.ai", Year: "2026", Stack: "JS · Chrome MV3 · LLMs", URL: site + "/Fill.ai/",
		About: "Chrome extension that fills web forms with AI from your resume. Every answer must cite a profile field or it is thrown out; a 121-check end-to-end suite runs on every push, and releases go out through CI/CD."},
	{Name: "Dacx", Year: "2026", Stack: "Flutter · Dart · Python", URL: site + "/Dacx/",
		About: "Turns an Android phone into a wireless Stream Deck for a Windows PC, over local WiFi with no cloud and no account: app keys, shortcuts, a trackpad, a volume knob and a Spotify remote. Public release, 400+ tests on every push."},
	{Name: "MindFirst", Year: "2025", Stack: "Next.js · Flask · Prisma", URL: github + "/Mind-First",
		About: "Mental health screening, a team project: a GAD-7 style pre-screen run through a Random Forest decides who takes one of 7 condition tests, then hands back self-help and a doctor booking."},
	{Name: "Pops & Order Control", Year: "2026", Stack: "Flutter · Dart · SQLite",
		About: "Two offline Android apps for real small businesses: an order tracker that replaced a fabrication firm's paper diary, and a food stall order board on transactional SQLite with 13 unit tests."},
	{Name: "Shellfolio", Year: "2026", Stack: "Go · SSH · Linux", URL: github + "/Shellfolio",
		About: "This portfolio in a terminal: ssh mosambiswas.com. One Go binary on a Linux VPS with auto-renewed TLS, per-IP rate limiting, session caps and a least-privilege systemd service."},
	{Name: "PixelForge", Year: "2025", Stack: "Python · PyTorch · GANs", URL: github + "/PixelForge",
		About: "Leukemia cell classification on C-NMC, a team project: 0.89 ROC-AUC, 95% recall; a custom spectral-norm GAN augments scarce data."},
}

var portfolio = []project{
	{Name: "AMINAL", Tagline: "Local-first voice assistant for Windows", Year: "2026",
		Stack: "Python · Whisper · Ollama", Stat: "Local", StatFor: "voice, vision and memory on your own GPU, nothing leaves the machine",
		About: "Speech, LLM intent, vision and text-to-speech, all on-device. 115K+ lines of Python, 250+ commands, 3,900+ tests. An active project, still being extended.",
		URL:   github + "/Aminal-Public"},
	{Name: "Locals", Tagline: "AI users that test your apps", Year: "2026", Badge: "Live",
		Stack: "Python · Ollama · Agents", Stat: "114", StatFor: "AI users from 9 job families, they try your app and say where they got stuck",
		About: "A small town of AI users on your own machine. Each local has a job and a workday, uses web apps in a real browser and Android apps on an emulator, and says where they got stuck. Human limits are enforced in code, not the prompt. 114 draft locals from 9 job families, all on a small local model.",
		URL:   site + "/Locals/"},
	{Name: "Fill.ai", Tagline: "AI form-filling Chrome extension", Year: "2026", Badge: "Install",
		Stack: "JS · Chrome MV3 · LLMs", Stat: "121", StatFor: "end-to-end checks on every push, no uncited answers",
		About: "Fills web forms from your resume. It learns from what you type, handles Google Forms and Select2, and refuses to invent: an answer with no profile field behind it never reaches the page. 121 end-to-end checks in Chrome on every push; released by CI/CD.",
		URL:   site + "/Fill.ai/"},
	{Name: "MindFirst", Tagline: "Mental-health screening platform", Year: "2025",
		Stack: "Next.js · Flask · Prisma", Stat: "7", StatFor: "condition tests, gated by a GAD-7 style pre-screen",
		About: "Mental health screening that starts before anyone knows what is wrong: a GAD-7 style pre-screen goes through a Random Forest, seven condition tests narrow it down, and the results hand back self-help and a doctor booking. A team project.",
		URL:   github + "/Mind-First"},
	{Name: "PixelForge", Tagline: "Medical imaging with CNNs & GANs", Year: "2025",
		Stack: "PyTorch · GANs", Stat: "0.89", StatFor: "ROC-AUC on leukemia detection, custom GAN augments scarce data",
		About: "Leukemia cell classification on C-NMC at 0.89 ROC-AUC and 95% recall. Labelled cells are scarce, so a custom spectral-norm GAN makes more. A team project.",
		URL:   github + "/PixelForge"},
	{Name: "PixelShift", Tagline: "In-browser batch image converter", Year: "2025", Badge: "Live",
		Stack: "Vanilla JS · Canvas", Stat: "Zero", StatFor: "uploads, batch image conversion entirely in the browser",
		About: "Drop in a batch of images and convert them all without anything leaving your machine. Runs entirely in the browser.",
		URL:   site + "/PixelShift/"},
	{Name: "Rail Mitra", Tagline: "Railway platform & track optimizer", Year: "2025",
		Stack: "Python · OR-Tools", Stat: "Zero", StatFor: "conflict schedules, constraint programming assigns platforms & tracks",
		About: "Assigns trains to platforms and tracks with constraint programming, so the schedule it hands back has no conflicts in it. A team project.",
		URL:   github + "/RailMind"},
	{Name: "IntelliStatement", Tagline: "LLM bank-statement analyzer", Year: "2025",
		Stack: "FastAPI · Streamlit", Stat: "LLM", StatFor: "extraction from PDFs & images, insights via FastAPI + Streamlit",
		About: "Reads bank statements from PDFs and photos, pulls every transaction into structured data with an LLM, then charts where the money went. A team project.",
		URL:   github + "/LLM-bank-statement-analyzer"},
	{Name: "Committee Connect", Tagline: "Android app for college committees", Year: "2024",
		Stack: "Android · Java · Firebase", Stat: "4", StatFor: "built by a team of four, real-time Firebase sync for committees",
		About: "A native Android app for running college committees, built by a team of four as a RAIT mini project, with Firebase Realtime Database for sync.",
		URL:   github + "/CommitteesManagement"},
	{Name: "Sim Sim", Tagline: "Voice-driven AI desktop assistant", Year: "2024",
		Stack: "Python · PySide6", Stat: "23", StatFor: "voice commands, from alarms to WhatsApp, in a PySide6 GUI",
		About: "An AI desktop assistant you can talk to or type at: voice commands for the quick things, a conversational GUI for the rest. A team project.",
		URL:   github + "/SimSim-Virtual-Assistant"},
	{Name: "Flex Card", Tagline: "Hardware-spec card generator", Year: "2024",
		Stack: "Python · PyQt5", Stat: "PNG", StatFor: "share-ready spec cards, scans your hardware, exports one click later",
		About: "A Windows desktop app that scans your hardware and exports a polished PNG summary card, ready to share.",
		URL:   github + "/Flex-Card"},
	{Name: "To-Do", Tagline: "Full-stack task boards with auth", Year: "2024", Badge: "Live",
		Stack: "Node.js · JS", Stat: "E2E", StatFor: "task boards with auth, Node backend to front-end, the whole loop",
		About: "Task boards with sign-in, from the Node backend to the front end. Small, but the whole loop.",
		URL:   site + "/To-Do/"},
}

type paper struct {
	Title, Venue, Role, Summary, URL string
}

var research = paper{
	Title:   "Comparative Analysis of Psychometric Data for Assessing Mental Health Testing Needs Using Machine Learning Models",
	Venue:   "IEEE Xplore · Proc. ICAIIHI 2025",
	Role:    "Co-author",
	Summary: "Benchmarked Logistic Regression, Random Forest, SVM, XGBoost and LightGBM on 28.5K PHQ-9 / GAD-7 records (stratified 5-fold CV, paired t-tests). Logistic Regression led at 99% accuracy with SHAP explanations, and the pre-screening flow roughly halves screening overhead.",
	URL:     site + "/ResearchPaper.pdf",
}

type school struct {
	Name, When, Detail string
}

var education = school{
	Name:   "Ramrao Adik Institute of Technology",
	When:   "2022 / 2026",
	Detail: "B.Tech in Computer Engineering (Major: Artificial Intelligence and Data Science) · D. Y. Patil Deemed to be University · CGPA 7.5 · Navi Mumbai",
}

type skill struct {
	Group, Items string
}

var stack = []skill{
	{"Programming", "Python, JavaScript, TypeScript, Java, Dart, Go, SQL, C++, C, HTML, CSS, Object-Oriented Programming, Data Structures and Algorithms"},
	{"AI / ML", "Machine Learning, Deep Learning, Natural Language Processing (NLP), Computer Vision, Data Preprocessing, Model Evaluation, PyTorch, TensorFlow, scikit-learn, XGBoost, SHAP, OpenCV, NumPy"},
	{"Generative AI", "Large Language Models (LLMs), AI Agents, Retrieval-Augmented Generation (RAG), Vector Embeddings, Prompt Engineering, OpenAI API, Gemini API, Claude API, Ollama, Structured Outputs (JSON Schema)"},
	{"Backend & Web", "FastAPI, Flask, Node.js, Express.js, Next.js, React, Angular, REST APIs, WebSockets, Chrome Extensions"},
	{"Mobile & Data", "Flutter, Android (Java), SQLite, MySQL, PostgreSQL, MongoDB, Firebase, Prisma, Pandas, Streamlit"},
	{"DevOps & Practices", "Git, GitHub Actions (CI/CD), Linux, AWS, Unit Testing, E2E Testing, Postman, Agile, Scrum"},
}

var leadership = []string{
	"Technical Head · Photocircle RAIT, 2024 / 2025. Ran 3 workshops for 75+ students; participation up 60%.",
	"Google Developer Groups · 25+ codelabs completed, Google Cloud Innovator.",
	"Hacktoberfest, and the Smart India Hackathon 2025 internal round.",
}

// The About tab. Written the way the homepage talks.
var aboutText = []string{
	"I'm a B.Tech AI & Data Science graduate from RAIT, D.Y. Patil University, and I spent those years turning coursework into shipped software: ML pipelines, Android apps, web tools and one peer-reviewed paper.",
	"The honest version: I learn by building, break things politely, then fix them properly. I care about the whole loop, from a model's confusion matrix to the button a person actually presses. The messy middle, data cleaning, edge cases, the last 10 percent, is where most of the real work lives.",
	"Away from the keyboard I photograph things. I was Technical Head of Photocircle RAIT, and the pictures live at mosambiswas.com/sheichobi.",
}

var numbers = []struct{ N, What string }{
	{"20+", "projects shipped"},
	{"25+", "Google codelabs"},
	{"01", "IEEE publication"},
	{"03", "years behind the lens"},
}
