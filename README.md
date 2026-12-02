<!-- ═══════════════════════════════  HEADER  ═══════════════════════════════ -->

<p align="center">
  <img src="https://capsule-render.vercel.app/api?type=waving&color=0:0d1117,55:1f6feb,100:58a6ff&height=190&section=header&text=Salomon%20Avila&fontSize=56&fontColor=ffffff&fontAlignY=36&desc=Systems%20Engineer%20%C2%B7%20Distributed%20Systems%20%C2%B7%20Infrastructure&descSize=17&descAlignY=58&animation=fadeIn" alt="Salomon Avila" width="100%" />
</p>

<p align="center">
  <a href="https://github.com/SalomonAvila">
    <img src="https://readme-typing-svg.demolab.com?font=JetBrains+Mono&weight=500&size=18&duration=3200&pause=900&color=58A6FF&center=true&vCenter=true&width=640&lines=I+build+systems+that+keep+running+when+nodes+don't.;MapReduce+engine+in+Go+%C2%B7+gRPC+%C2%B7+Kubernetes;Rust+TUI+shipped+on+Fedora+COPR;Self-hosted+GPU+homelab%3A+local+LLMs%2C+RAG%2C+Whisper;Teaching+Distributed+Systems+to+the+next+cohort." alt="Typing intro" />
  </a>
</p>

<p align="center">
  <a href="https://salomonavila-portafolio.vercel.app/"><img src="https://img.shields.io/badge/Portfolio-salomonavila-1f6feb?style=flat-square&logo=vercel&logoColor=white" alt="Portfolio" /></a>
  <a href="https://co.linkedin.com/in/salomon-avila-271b49220"><img src="https://img.shields.io/badge/LinkedIn-Salomon%20Avila-0A66C2?style=flat-square&logo=linkedin&logoColor=white" alt="LinkedIn" /></a>
  <a href="mailto:salomon.avila2506@gmail.com"><img src="https://img.shields.io/badge/Email-Get%20in%20touch-EA4335?style=flat-square&logo=gmail&logoColor=white" alt="Email" /></a>
  <a href="https://codeforces.com/profile/Avila_Sa"><img src="https://img.shields.io/badge/Codeforces-Avila__Sa-1F8ACB?style=flat-square&logo=codeforces&logoColor=white" alt="Codeforces" /></a>
  <img src="https://img.shields.io/badge/Bogot%C3%A1%2C%20Colombia-UTC--5-2ea043?style=flat-square&logo=googlemaps&logoColor=white" alt="Location" />
</p>

<p align="center">
  <img src="https://img.shields.io/badge/%E2%9A%A1%20Open%20to-SWE%20%C2%B7%20SRE%20%C2%B7%20DevOps%20%C2%B7%20Platform%20internships%20%26%20junior%20roles-ffd33d?style=for-the-badge&labelColor=0d1117" alt="Open to work" />
</p>

---

## `$ whoami`

```yaml
name:       Salomon Alfredo Avila Larrotta
role:       Systems Engineering student @ Pontificia Universidad Javeriana  (GPA 4.23 / 5.00, class of 2027)
focus:      [distributed systems, cloud-native infrastructure, reliability, developer tooling]
community:  President — ACM Student Chapter, Javeriana  ·  ICPC regional competitor
teaching:   4 TA roles · 140+ students mentored · Distributed Systems, Software Design, C++
self_hosts: a GPU homelab running local LLMs, a private RAG, speech-to-text and Go services
motto:      "If it isn't measured, containerized and documented, it isn't done."
```

I like the layer where software meets the machine: schedulers that survive a dead worker, pipelines that
chew through millions of rows without loading them into memory, and tools that make a Linux box legible at a
glance. Most of what I build ends up either **distributed**, **self-hosted**, or **used to teach someone else**.

---

## 🚀 Featured work

<table>
<tr>
<td width="50%" valign="top">

### 🦀 [memtop](https://github.com/SalomonAvila/memtop)
**System info + live resource monitor in one terminal screen.**

Rust + `ratatui`. CPU, RAM, disks, GPU (NVIDIA/AMD/Intel), network and an htop-style process view with
search, sorting and signals. English & Spanish UI.

- 📦 Static **musl** binaries for `x86_64` / `aarch64`, SHA-256 checksums
- 🎩 Packaged on **Fedora COPR** (F43 → Rawhide): `dnf install memtop`
- 🏷️ 3 tagged releases with CI-built artifacts

![Rust](https://img.shields.io/badge/Rust-000?style=flat-square&logo=rust) ![ratatui](https://img.shields.io/badge/ratatui-TUI-444?style=flat-square) ![Fedora](https://img.shields.io/badge/COPR-Fedora-51A2DA?style=flat-square&logo=fedora&logoColor=white)

</td>
<td width="50%" valign="top">

### 🗺️ [Distributed MapReduce over SECOP II](https://github.com/SalomonAvila/DistributedProcessing)
**A MapReduce engine written from scratch in Go — no Hadoop, no Spark.**

Master–Worker over **gRPC**, deployed on **Kubernetes**. Computes procurement-risk indicators across
Colombia's public contracting data (**9M+ rows**), then joins them with a distributed reduce-side join.

- 💓 Heartbeats, timeout detection and **chunk reassignment** (target ≤ 15 s recovery)
- 📏 Byte-offset indexing — the dataset is never fully loaded in memory
- 🔎 Results exposed via a **hybrid RAG** (SQL + pgvector) for natural-language queries

![Go](https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white) ![gRPC](https://img.shields.io/badge/gRPC-244c5a?style=flat-square&logo=grpc) ![Kubernetes](https://img.shields.io/badge/K8s-326CE5?style=flat-square&logo=kubernetes&logoColor=white)

</td>
</tr>
<tr>
<td width="50%" valign="top">

### 🧠 [Private, local RAG](https://github.com/SalomonAvila/RAG)
**Ask questions over your own code, notes and PDFs — nothing leaves the LAN.**

Hybrid retrieval (dense `nomic-embed-text` + **BM25**, fused with **RRF**), multilingual
**cross-encoder reranking**, follow-up query rewriting and a zero-match guard against hallucinated answers.

- ⚡ Incremental indexing with CocoIndex fingerprints (0.0 s re-index when nothing changed)
- 📄 25+ code languages, PDF, DOCX, Markdown, Typst, notebooks
- 🖥️ FastAPI + SSE streaming UI, plus a native GTK desktop app

![Python](https://img.shields.io/badge/Python-3776AB?style=flat-square&logo=python&logoColor=white) ![Qdrant](https://img.shields.io/badge/Qdrant-DC244C?style=flat-square) ![Ollama](https://img.shields.io/badge/Ollama-000?style=flat-square&logo=ollama)

</td>
<td width="50%" valign="top">

### 🏠 Homelab — "la torre"
**A Fedora + GTX 1660 box that runs my own little platform.**

Everything as code: Docker Compose stacks and systemd units for Ollama, Qdrant, the RAG above, a
GPU **faster-whisper** transcriber, a Django + PostgreSQL app and two Go services
(system monitor & task tracker).

- 🔐 Caddy reverse proxy with per-service auth, LAN-only firewall, key-only SSH
- 💾 Automated nightly database backups via cron
- 📉 Go monitor at ~10 MB RAM reading `nvidia-smi`, sensors, Docker & Ollama

![Docker](https://img.shields.io/badge/Docker-2496ED?style=flat-square&logo=docker&logoColor=white) ![Caddy](https://img.shields.io/badge/Caddy-1F88C0?style=flat-square&logo=caddy&logoColor=white) ![systemd](https://img.shields.io/badge/systemd-30D475?style=flat-square&logo=linux&logoColor=black)

</td>
</tr>
<tr>
<td width="50%" valign="top">

### 🏁 [Pa'lante](https://github.com/SalomonAvila/Pa-lante) — *Platanus Hack 26*
**Personal-finance data infrastructure, built in a hackathon weekend.**

Extracts financial context trapped in bank emails and password-protected PDFs, normalizes it into one
traceable model, and serves it through an API and an **MCP server** so AI agents can use it — only with
the owner's explicit consent.

![TypeScript](https://img.shields.io/badge/TypeScript-3178C6?style=flat-square&logo=typescript&logoColor=white) ![Bun](https://img.shields.io/badge/Bun-000?style=flat-square&logo=bun) ![Supabase](https://img.shields.io/badge/Supabase-3FCF8E?style=flat-square&logo=supabase&logoColor=white) ![MCP](https://img.shields.io/badge/MCP-server-6E56CF?style=flat-square)

</td>
<td width="50%" valign="top">

### 🛒 BuyIt <sub>· code on request</sub>
**Tell it a recipe; it builds the cheapest cart across supermarkets.**

Native Android app backed by a **concurrent Go scraper** for real-time prices and stock, plus an LLM
layer that turns natural-language recipes into ingredients and solves for the lowest-cost cross-store cart.

![Kotlin](https://img.shields.io/badge/Kotlin-7F52FF?style=flat-square&logo=kotlin&logoColor=white) ![Go](https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white) ![LLM](https://img.shields.io/badge/LLM-integration-black?style=flat-square)

</td>
</tr>
</table>

<details>
<summary><b>📂 More projects</b> — full-stack apps, distributed C++, HPC simulators, ML</summary>
<br />

| Project | What it is | Stack |
|---|---|---|
| [**VigilApp**](https://github.com/SalomonAvila/ProyectoWeb) | Containerized incident-management monorepo with automated DB bootstrap | Angular 21 SSR · Spring Boot · PostgreSQL · Docker Compose |
| [**ZeroMQ distributed system**](https://github.com/SalomonAvila/Proyecto_sistemas_distribuidos) | Multi-node, multi-site async system load-tested with Locust | C++ · ZeroMQ · PostgreSQL · Make |
| [**Hadoop × Spark 3D**](https://github.com/SalomonAvila/HPC-HadoopSpark) | Interactive simulator of HDFS replication, YARN, RDD lineage & fault tolerance | Three.js · WebGL |
| [**MapReduce 3D**](https://github.com/SalomonAvila/HPC-MapReduce) · [**MLlib Simulator**](https://github.com/SalomonAvila/MLlib-Simulador) | Visual, step-by-step explainers for MapReduce and Spark decision trees | Three.js |
| [**Spark MLlib on HDFS**](https://github.com/SalomonAvila/PySpark) | CRISP-DM binary classification pipelines on imbalanced data | PySpark · MLlib · Hadoop |
| [**Machine Learning labs**](https://github.com/SalomonAvila/MachineLearning) | Naive Bayes, K-means, PCA, neural nets, One-Class SVM anomaly detection | Python · scikit-learn |
| [**Lagrange & cubic splines**](https://github.com/SalomonAvila/Lagrange-polynomials-and-tracers) | Numerical interpolation study with error analysis and a Typst report | C++17 · Python · Typst |
| [**Pokémon Torre Ingeniería**](https://github.com/SalomonAvila/Pokmon-Torre-Ingeniera) | 2D turn-based RPG set in the university's engineering tower | Unity 6 · C# |
| [**Shikaku Solver**](https://github.com/SalomonAvila/Shikaku-Solver) | Algorithm-analysis project: grid-partition puzzle solver with a Tkinter MVC UI | Python |

</details>

---

## 🌱 Community & open source

<table>
<tr>
<td valign="top" width="60%">

**President — ACM Student Chapter, Javeriana** <sub>(Board Director → President, 2026)</sub>

Led chapter operations and the design and delivery of CS & software-engineering courses, while staying a
hands-on contributor to the chapter's own software:

- [**UniApp**](https://github.com/CapituloJaverianoACM/UniApp-ACM) — offline-first university planner: prerequisite graphs, GPA simulation, conflict-free schedule generation, Supabase sync
- [**ACM Web Platform**](https://github.com/CapituloJaverianoACM/ACM-Web-Page-UI) — official chapter site (Next.js · Bun · Tailwind)
- [**acm-api**](https://github.com/CapituloJaverianoACM/acm-api) & [**acm-cli**](https://github.com/CapituloJaverianoACM/acm-cli) — REST API and the CLI used to manage site content

**Coordinator — Virtualization & Cloud Computing Research Group** <sub>(2026)</sub>
Designed and ran workshops on Linux fundamentals, Docker and Kubernetes.

</td>
<td valign="top" width="40%">

**🎓 Teaching**

| Course | Period |
|---|---|
| Distributed Systems | 2026 |
| Software Analysis & Design | 2025 – 2026 |
| Advanced Programming | 2024 – 2025 |
| Intro to Programming | 2024 |

I also build teaching tools:
[C++ VisualLab](https://github.com/SalomonAvila/Visualizador) — a zero-build visualizer for memory, arrays,
structs and call stacks — and the
[Distributed Systems lab repo](https://github.com/SalomonAvila/Introduccion-Distribuidos)
(Adapter, Sidecar, Ambassador & Pub/Sub on Docker/K8s).

</td>
</tr>
</table>

---

## 🧰 Toolbox

<p align="center"><b>Languages</b><br/><br/>
  <img src="https://skillicons.dev/icons?i=go,rust,cpp,c,java,kotlin,py,ts,bash&perline=9" alt="Languages" />
</p>

<p align="center"><b>Infrastructure & Cloud</b><br/><br/>
  <img src="https://skillicons.dev/icons?i=linux,docker,kubernetes,aws,azure,prometheus,githubactions,vercel&perline=8" alt="Infrastructure" />
</p>

<p align="center"><b>Backend, Data & Frontend</b><br/><br/>
  <img src="https://skillicons.dev/icons?i=spring,fastapi,django,elysia,bun,postgres,supabase,angular,nextjs,tailwind,threejs&perline=11" alt="Frameworks" />
</p>

<p align="center">
  <img src="https://img.shields.io/badge/gRPC-244c5a?style=flat-square&logo=grpc&logoColor=white" alt="gRPC" />
  <img src="https://img.shields.io/badge/ZeroMQ-DF0000?style=flat-square&logo=zeromq&logoColor=white" alt="ZeroMQ" />
  <img src="https://img.shields.io/badge/MQTT-660066?style=flat-square&logo=mqtt&logoColor=white" alt="MQTT" />
  <img src="https://img.shields.io/badge/Apache%20Spark-E25A1C?style=flat-square&logo=apachespark&logoColor=white" alt="Spark" />
  <img src="https://img.shields.io/badge/Hadoop-66CCFF?style=flat-square&logo=apachehadoop&logoColor=black" alt="Hadoop" />
  <img src="https://img.shields.io/badge/Qdrant-DC244C?style=flat-square" alt="Qdrant" />
  <img src="https://img.shields.io/badge/Ollama-000000?style=flat-square&logo=ollama&logoColor=white" alt="Ollama" />
  <img src="https://img.shields.io/badge/Caddy-1F88C0?style=flat-square&logo=caddy&logoColor=white" alt="Caddy" />
  <img src="https://img.shields.io/badge/Locust-2E7D32?style=flat-square" alt="Locust" />
  <img src="https://img.shields.io/badge/Typst-239DAD?style=flat-square&logo=typst&logoColor=white" alt="Typst" />
</p>

---

## 📊 Activity

<p align="center">
  <img src="https://streak-stats.demolab.com/?user=SalomonAvila&theme=transparent&hide_border=true&ring=1f6feb&fire=58a6ff&currStreakLabel=58a6ff&sideLabels=8b949e&currStreakNum=8b949e&sideNums=8b949e&dates=8b949e" alt="GitHub streak" height="165" />
</p>

---

## 📜 Certifications

<table>
<tr>
<td>☁️ <b>AWS Academy Graduate</b> — Cloud Foundations <sub>2026</sub></td>
<td>🤖 <b>Claude Academy</b> — Claude 101 · Claude Code 101 <sub>2026</sub></td>
</tr>
<tr>
<td>🔷 <b>Microsoft</b> — Intro to Azure Cloud Services <sub>2025</sub></td>
<td>▲ <b>Coursera</b> — Introduction to Next.js <sub>2025</sub></td>
</tr>
<tr>
<td colspan="2">🤝 <b>IBM</b> — Developing Interpersonal Skills <sub>2025</sub></td>
</tr>
</table>

---

<p align="center">
  <b>Building something distributed, self-hosted or just hard? I'd love to hear about it.</b><br/>
  <a href="mailto:salomon.avila2506@gmail.com">salomon.avila2506@gmail.com</a> ·
  <a href="https://co.linkedin.com/in/salomon-avila-271b49220">LinkedIn</a> ·
  <a href="https://salomonavila-portafolio.vercel.app/">Portfolio</a>
</p>

<p align="center">
  <img src="https://capsule-render.vercel.app/api?type=waving&color=0:58a6ff,45:1f6feb,100:0d1117&height=110&section=footer" alt="" width="100%" />
</p>
