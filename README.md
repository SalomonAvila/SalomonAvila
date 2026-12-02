<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./assets/terminal-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="./assets/terminal-light.svg" />
    <img src="./assets/terminal-dark.svg" alt="Animated terminal displaying Salomon Avila's active workloads across Rust, Go, Kubernetes, and homelab infrastructure" width="100%" />
  </picture>
</p>

<p align="center">
  <a href="https://salomonavila-portafolio.vercel.app/"><kbd>Portfolio</kbd></a> ·
  <a href="https://co.linkedin.com/in/salomon-avila-271b49220"><kbd>LinkedIn</kbd></a> ·
  <a href="mailto:salomon.avila2506@gmail.com"><kbd>Email</kbd></a> ·
  <a href="https://codeforces.com/profile/Avila_Sa"><kbd>Codeforces</kbd></a> ·
  <code>Bogotá, Colombia (UTC-5)</code>
</p>

---

## `$ whoami`

I like the layer where software meets the machine: schedulers that survive a dead worker, data engines that chew through millions of rows without loading them into memory, and small native tools that make a Linux host legible at a glance. Most of what I build ends up **distributed**, **self-hosted**, or **used to teach someone else**.

<!-- START:now -->
Recently active in public repos: [`Pokmon-Torre-Ingeniera`](https://github.com/SalomonAvila/Pokmon-Torre-Ingeniera) (`C#`) — pushed `2026-11-25` · [`RAG`](https://github.com/SalomonAvila/RAG) (`Python`) — pushed `2026-11-25` · [`PySpark`](https://github.com/SalomonAvila/PySpark) (`Jupyter Notebook`) — pushed `2026-11-25`.
<!-- END:now -->

---

## `$ ls -la ~/systems`

### [`memtop`](https://github.com/SalomonAvila/memtop) — `Rust · ratatui · Fedora COPR`
System information and live resource monitor in a single terminal screen. Tracks CPU, RAM, disks, GPU (NVIDIA/AMD/Intel), network, and an htop-style process view with search, sorting, and signals in English & Spanish.
<!-- START:memtop -->
- **Latest release:** [`v0.2.0`](https://github.com/SalomonAvila/memtop/releases/tag/v0.2.0) (2026-11-08) · 3 tagged releases · static musl `x86_64`/`aarch64` + Fedora COPR (`dnf install memtop`)
<!-- END:memtop -->

### [`DistributedProcessing`](https://github.com/SalomonAvila/DistributedProcessing) — `Go · gRPC · Kubernetes`
A MapReduce engine written from scratch in Go (no Hadoop, no Spark) over Colombia's public procurement data (**SECOP II**: ~9.14M procurement processes + ~6M electronic contracts).
- **Master–Worker over gRPC** on a 4-node physical cluster (1 master + 3 workers) with heartbeat timeout detection and chunk reassignment.
- **Byte-offset chunking** so multi-million-row CSVs are never loaded into memory at once.
- Computes 3 risk indicators in parallel (Competition, Price Deviation, Supplier Concentration) + Stage 2 join, with distributed join and a PostgreSQL + `pgvector` hybrid RAG query layer in progress.

### [`RAG`](https://github.com/SalomonAvila/RAG) — `Python · Qdrant · Ollama · FastAPI · GTK`
Private, LAN-only retrieval over local codebases, notes, PDFs, DOCX, Markdown, and Typst.
- Hybrid retrieval (`nomic-embed-text` dense vectors + **BM25**, fused with **RRF**) + multilingual cross-encoder reranking and zero-match hallucination guard.
- Incremental indexing via CocoIndex fingerprints, SSE streaming web UI, and a native GTK desktop client.

### Homelab — `"la torre"` — `Fedora 43 · Docker Compose · Caddy · systemd · Go`
Self-hosted GPU server (**12 cores · 31 GB RAM · GTX 1660 SUPER 6 GB**) running strictly on LAN with zero cloud dependencies: Caddy reverse proxy with per-service auth, Ollama, a GPU `faster-whisper` transcriber with automatic VRAM handoff to Ollama, the local RAG stack, a Django + PostgreSQL app with nightly cron backups, and two custom Go services (a ~10 MB RAM host monitor and a task tracker).

### [`Pa'lante`](https://github.com/SalomonAvila/Pa-lante) & BuyIt <sub>(code on request)</sub>
- **Pa'lante** (*Platanus Hack 26* · `TypeScript · Bun · Supabase · MCP`): extracts personal-finance context from bank emails and password-protected PDFs into a traceable API + consent-gated MCP server.
- **BuyIt** (`Kotlin · Go · LLM`): native Android app backed by a concurrent Go scraper for real-time supermarket pricing/stock and an LLM layer that turns recipes into lowest-cost cross-store carts.

<details>
<summary><code>$ ls ~/archive</code> — more public projects (C++ distributed systems, VigilApp, 3D HPC simulators, ML)</summary>
<br />

| Project | Summary | Stack |
|---|---|---|
| [**VigilApp**](https://github.com/SalomonAvila/ProyectoWeb) | Containerized incident-management monorepo with automated DB bootstrap | Angular · Spring Boot · PostgreSQL · Docker Compose |
| [**ZeroMQ Distributed System**](https://github.com/SalomonAvila/Proyecto_sistemas_distribuidos) | Multi-node async messaging architecture load-tested with Locust | C++ · ZeroMQ · PostgreSQL · Make |
| [**Distributed Systems Labs**](https://github.com/SalomonAvila/Introduccion-Distribuidos) | Course labs for Adapter, Sidecar, Ambassador & Pub/Sub patterns | C++ · Docker · Kubernetes |
| [**C++ VisualLab**](https://github.com/SalomonAvila/Visualizador) | Zero-build memory, pointer, struct, and call-stack visualizer for students | JavaScript |
| [**Hadoop × Spark 3D**](https://github.com/SalomonAvila/HPC-HadoopSpark) · [**MapReduce 3D**](https://github.com/SalomonAvila/HPC-MapReduce) · [**MLlib Simulator**](https://github.com/SalomonAvila/MLlib-Simulador) | Interactive 3D explainers for HDFS replication, YARN, RDD lineage, MapReduce, and decision trees | Three.js · WebGL |
| [**PySpark MLlib**](https://github.com/SalomonAvila/PySpark) · [**ML Labs**](https://github.com/SalomonAvila/MachineLearning) | Binary classification on imbalanced data, clustering, PCA, and One-Class SVM anomaly detection | PySpark · Python · scikit-learn |
| [**Lagrange & Cubic Splines**](https://github.com/SalomonAvila/Lagrange-polynomials-and-tracers) | Numerical interpolation error analysis with a Typst technical report | C++17 · Python · Typst |
| [**Shikaku Solver**](https://github.com/SalomonAvila/Shikaku-Solver) | Algorithm analysis grid-partition solver with Tkinter MVC interface | Python |
| [**Pokémon Torre Ingeniería**](https://github.com/SalomonAvila/Pokmon-Torre-Ingeniera) | 2D turn-based RPG set in the university's engineering building | Unity 6 · C# |

</details>

---

## `$ cat architecture.mmd`

<details open>
<summary><b>MapReduce Engine over SECOP II</b> — Go Master–Worker + gRPC on Kubernetes</summary>

```mermaid
flowchart LR
    CSV[("SECOP II CSVs\n9.14M processes\n6M contracts")] --> CH["Byte-Offset Chunker\n(zero full-file RAM load)"]
    CH --> MASTER["Master (Go)\nTask Queue + Heartbeat Monitor\n& Timeout Reassignment"]

    subgraph K8S["Kubernetes Worker Pool (gRPC)"]
        W1["Worker 1\nMap -> Shuffle -> Reduce"]
        W2["Worker 2\nMap -> Shuffle -> Reduce"]
        W3["Worker 3\nMap -> Shuffle -> Reduce"]
        W1 <--> W2
        W2 <--> W3
        W1 <--> W3
    end

    MASTER -- "gRPC AssignTask / Heartbeat" --> W1
    MASTER -- "gRPC AssignTask / Heartbeat" --> W2
    MASTER -- "gRPC AssignTask / Heartbeat" --> W3

    W1 & W2 & W3 --> JOIN["Stage 2: Reduce-Side Join\n(Competition · Price · Concentration)"]
    JOIN -. "in progress" .-> PG[("PostgreSQL\n+ pgvector")]
    PG -. "in progress" .-> RAG["Hybrid RAG\n(SQL + Semantic Search)"]
```

</details>

<details>
<summary><b>Homelab ("la torre")</b> — LAN-only Fedora 43 GPU platform (sanitized topology)</summary>

```mermaid
flowchart TB
    LAN["LAN Clients"] --> FW["LAN-Only Firewall\n(no WAN exposure · key-only SSH)"]
    FW --> CADDY["Caddy Reverse Proxy\n(per-service auth)"]

    subgraph HOST["Fedora 43 · 12 cores · 31 GB RAM · GTX 1660 SUPER 6 GB"]
        subgraph DOCKER["Docker Compose Plane"]
            RAGUI["Private RAG + Live Indexer"] --> QDRANT[("Qdrant Vector DB")]
            DJANGO["Django App"] --> PG[("PostgreSQL")]
            CRON["Nightly Cron Backup"] -. "pg_dump" .-> PG
        end

        subgraph SYSTEMD["Native systemd Services"]
            OLLAMA["Ollama\n(local LLM inference)"]
            WHISPER["faster-whisper\n(GPU STT)"]
            MON["Go System Monitor\n(~10 MB RAM)"]
            TASKS["Go Task Tracker"]
        end
    end

    CADDY --> RAGUI & DJANGO & MON & TASKS & WHISPER
    RAGUI --> OLLAMA
    WHISPER -. "VRAM handoff\n(unloads idle models)" .-> OLLAMA
    MON -. "nvidia-smi · sensors · docker" .-> HOST
```

</details>

---

## `$ chaosctl status` — Interactive 5-Node Raft Cluster

Can you take down quorum? This README runs a live **5-node Raft consensus simulator** backed by [`state/cluster.json`](./state/cluster.json) and a GitHub Actions workflow written in Go. Click any action below to open a pre-filled issue — the workflow validates the command, runs leader election & quorum math (`3/5` required), updates the topology SVG and README, replies on your issue, and closes it automatically.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./assets/cluster-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="./assets/cluster-light.svg" />
    <img src="./assets/cluster-dark.svg" alt="Live 5-node Raft consensus cluster topology showing leader, followers, offline nodes, and quorum state" width="100%" />
  </picture>
</p>

<!-- START:chaos -->
| Node | Zone | State | Inject / Recover |
|---|---|---|---|
| `node-01` | `az-a` | ★ **Leader** | [⚡ Kill `node-01`](https://github.com/SalomonAvila/SalomonAvila/issues/new?title=chaos%3Akill%3Anode-01&body=Click+%2A%2ACreate%2A%2A+to+inject+a+fault+on+node-01.+GitHub+Actions+will+re-run+Raft+leader+election%2C+update+the+profile+README%2C+and+close+this+issue+automatically.) |
| `node-02` | `az-b` | ● Follower | [⚡ Kill `node-02`](https://github.com/SalomonAvila/SalomonAvila/issues/new?title=chaos%3Akill%3Anode-02&body=Click+%2A%2ACreate%2A%2A+to+inject+a+fault+on+node-02.+GitHub+Actions+will+re-run+Raft+leader+election%2C+update+the+profile+README%2C+and+close+this+issue+automatically.) |
| `node-03` | `az-c` | ● Follower | [⚡ Kill `node-03`](https://github.com/SalomonAvila/SalomonAvila/issues/new?title=chaos%3Akill%3Anode-03&body=Click+%2A%2ACreate%2A%2A+to+inject+a+fault+on+node-03.+GitHub+Actions+will+re-run+Raft+leader+election%2C+update+the+profile+README%2C+and+close+this+issue+automatically.) |
| `node-04` | `az-a` | ● Follower | [⚡ Kill `node-04`](https://github.com/SalomonAvila/SalomonAvila/issues/new?title=chaos%3Akill%3Anode-04&body=Click+%2A%2ACreate%2A%2A+to+inject+a+fault+on+node-04.+GitHub+Actions+will+re-run+Raft+leader+election%2C+update+the+profile+README%2C+and+close+this+issue+automatically.) |
| `node-05` | `az-b` | ● Follower | [⚡ Kill `node-05`](https://github.com/SalomonAvila/SalomonAvila/issues/new?title=chaos%3Akill%3Anode-05&body=Click+%2A%2ACreate%2A%2A+to+inject+a+fault+on+node-05.+GitHub+Actions+will+re-run+Raft+leader+election%2C+update+the+profile+README%2C+and+close+this+issue+automatically.) |

**Cluster status:** `HEALTHY` (`5/5` online · quorum requires `3`) · **Term:** `#1` · **Last event:** `cluster bootstrapped` by `@SalomonAvila` · [🔄 Reset cluster](https://github.com/SalomonAvila/SalomonAvila/issues/new?title=chaos%3Areset&body=Click+%2A%2ACreate%2A%2A+to+reset+all+5+Raft+nodes+back+to+HEALTHY.)
<!-- END:chaos -->

---

## `$ memtop --telemetry`

All visual telemetry below is rendered directly by [`cmd/profilegen`](./cmd/profilegen/main.go) (pure Go stdlib, zero external card APIs) on a scheduled GitHub Actions workflow.

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./assets/stats-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="./assets/stats-light.svg" />
    <img src="./assets/stats-dark.svg" alt="Self-generated GitHub telemetry card showing yearly contributions, commits, pull requests, public repositories, streak, and language mix" width="100%" />
  </picture>
</p>

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/SalomonAvila/SalomonAvila/output/contrib-3d-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset="https://raw.githubusercontent.com/SalomonAvila/SalomonAvila/output/contrib-3d-light.svg" />
    <img src="https://raw.githubusercontent.com/SalomonAvila/SalomonAvila/output/contrib-3d-dark.svg" alt="3D isometric contribution skyline generated in Go and stored on the output branch" width="100%" />
  </picture>
</p>

### Recent Public Activity

<!-- START:activity -->
| Date | Type | Repository | Event |
|---|---|---|---|
| `2026-11-25` | `PUSH` | [`SalomonAvila/RAG`](https://github.com/SalomonAvila/RAG) | [pushed commits](https://github.com/SalomonAvila/RAG/commits) |
| `2026-11-25` | `PUSH` | [`SalomonAvila/PySpark`](https://github.com/SalomonAvila/PySpark) | [pushed commits](https://github.com/SalomonAvila/PySpark/commits) |
| `2026-11-24` | `PUSH` | [`SalomonAvila/PokeRust`](https://github.com/SalomonAvila/PokeRust) | [pushed commits](https://github.com/SalomonAvila/PokeRust/commits) |
| `2026-11-23` | `PUSH` | [`SalomonAvila/Portafolio`](https://github.com/SalomonAvila/Portafolio) | [pushed commits](https://github.com/SalomonAvila/Portafolio/commits) |
| `2026-11-09` | `PR` | [`SalomonAvila/memtop`](https://github.com/SalomonAvila/memtop) | [merged: docs: add a screenshot to the README](https://github.com/SalomonAvila/memtop/pull/28) |
| `2026-11-09` | `PR` | [`SalomonAvila/memtop`](https://github.com/SalomonAvila/memtop) | [merged: fix(system): show ptyxis instead of its ptyxis-agent helper as …](https://github.com/SalomonAvila/memtop/pull/27) |
| `2026-11-08` | `RELEASE` | [`SalomonAvila/memtop`](https://github.com/SalomonAvila/memtop) | [published v0.2.0](https://github.com/SalomonAvila/memtop/releases/tag/v0.2.0) |

<sub>Last synced `2026-12-02 18:40 UTC` by `cmd/profilegen` (public repositories only).</sub>
<!-- END:activity -->

---

## `$ groups && crontab -l` — Community, Teaching & Stack

- **President — ACM Student Chapter, Pontificia Universidad Javeriana** *(Board Director → President, 2026)* · ICPC regional competitor. Core contributor to [**UniApp**](https://github.com/CapituloJaverianoACM/UniApp-ACM), [**ACM Web Platform**](https://github.com/CapituloJaverianoACM/ACM-Web-Page-UI), [**acm-api**](https://github.com/CapituloJaverianoACM/acm-api), and [**acm-cli**](https://github.com/CapituloJaverianoACM/acm-cli).
- **Coordinator — Virtualization & Cloud Computing Research Group** *(2026)* · Hands-on workshops on Linux, Docker, and Kubernetes.
- **Teaching Assistant (4 roles · 140+ students mentored)** · Distributed Systems *(2026)* · Software Analysis & Design *(2025–2026)* · Advanced Programming *(2024–2025)* · Intro to Programming *(2024)*.

| Layer | Technologies |
|---|---|
| **Languages** | `Go` · `Rust` · `C / C++` · `Python` · `Java` · `Kotlin` · `TypeScript` · `Bash` |
| **Infra & Distributed** | `Linux` · `Docker` · `Kubernetes` · `gRPC` · `ZeroMQ` · `Caddy` · `systemd` · `Prometheus` · `GitHub Actions` · `AWS` · `Azure` |
| **Data & Backend** | `PostgreSQL` · `Qdrant` · `Ollama` · `Apache Spark` · `Hadoop` · `FastAPI` · `Spring Boot` · `Django` · `Bun` · `Supabase` |
| **Tooling & Frontend** | `ratatui` · `Locust` · `Typst` · `Next.js` · `Angular` · `Three.js` |

---

## `$ man salomon` & `/etc/motd`

<details>
<summary><code>$ man salomon</code> — Unix manual page (education, teaching, certifications)</summary>

```text
SALOMON(1)                  Systems Engineer Manual                 SALOMON(1)

NAME
       salomon - Salomon Alfredo Avila Larrotta (Bogotá, Colombia)

SYNOPSIS
       salomon [--distributed] [--self-hosted] [--teach] [--rust | --go]

DESCRIPTION
       Systems Engineering student at Pontificia Universidad Javeriana
       (2023-07 .. 2027-09, GPA 4.23 / 5.00). Focused on distributed systems,
       reliability, cloud-native infrastructure, and developer tooling.

TEACHING (4 TA ROLES · 140+ STUDENTS)
       2026         Monitor - Distributed Systems (Docker/K8s lab guides)
       2025 - 2026  Monitor - Software Analysis & Design (JavaFX, SOLID, GRASP)
       2024 - 2025  Monitor - Advanced Programming (C++ memory, Java OOP)
       2024         Monitor - Intro to Programming (C++ fundamentals)

COMMUNITY
       2026         President, ACM Student Chapter (Javeriana) · ICPC regional
       2026         Coordinator, Virtualization & Cloud Research Group

CERTIFICATIONS
       2026         AWS Academy Graduate - Cloud Foundations
       2026         Claude Academy - Claude 101 & Claude Code 101
       2025         Microsoft - Intro to Azure Cloud Services
       2025         Coursera - Introduction to Next.js
       2025         IBM - Developing Interpersonal Skills

SEE ALSO
       memtop(1), DistributedProcessing(7), RAG(7)
       https://salomonavila-portafolio.vercel.app/
```

</details>

<details>
<summary><code>$ cat /etc/motd</code> — homelab login banner (sanitized)</summary>

```text
 ______________________________________________________________________
|  torre :: fedora 43 · 12 cores · 31 GB RAM · GTX 1660 SUPER (6 GB)   |
|----------------------------------------------------------------------|
|  network   : LAN-only firewall · key-only SSH · zero WAN ports       |
|  ingress   : caddy reverse proxy (per-service auth)                  |
|  ai plane  : ollama + faster-whisper (shared VRAM handoff) + qdrant  |
|  services  : local RAG · django+pg (nightly cron backup) · 2x Go svc |
|  principle : if an external API goes down, nothing here notices.     |
|______________________________________________________________________|
```

</details>
