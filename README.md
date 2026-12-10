 <div align="center">

<h1 align="center">
  <img src="build/appicon.png" width="48" alt="YTDown Logo" style="vertical-align: middle;">
  <span style="vertical-align: middle;">YTDown</span>
</h1>

### Download videos, audio & playlists, no command line needed.

A simple, free and open-source desktop app for Windows, powered by **yt-dlp** and **FFmpeg**.

[Latest Release](https://github.com/apdiaziiiiz/YTDown/releases/latest) · [Downloads](https://github.com/apdiaziiiiz/YTDown/releases) · [Stars](https://github.com/apdiaziiiiz/YTDown/stargazers) · [License](LICENSE) · ![Platform](https://img.shields.io/badge/Platform-Windows-0078D6?style=for-the-badge&logo=windows&logoColor=white)

[**⬇️ Download Latest Version**](https://github.com/apdiaziiiiz/YTDown/releases/latest) · [**🐞 Report a Bug**](https://github.com/apdiaziiiiz/YTDown/issues) · [**💡 Request a Feature**](https://github.com/apdiaziiiiz/YTDown/issues)

</div>

---

## 📑 Table of Contents

- [📖 Why YTDown?](#-why-ytdown)
- [✨ Features](#-features)
- [🚀 Quick Start](#-quick-start)
- [🛡️ Windows Security Warning](#️-windows-security-warning)
- [🖥️ How to Use](#️-how-to-use)
- [🛠️ Built With](#️-built-with)
- [🤝 Contributing](#-contributing)
- [⚖️ Legal Notice](#️-legal-notice)
- [📜 License](#-license)

---

## 📖 Why YTDown?

It all started when I wanted to download a course playlist so I could watch it offline. I searched for an application that could help me, but most of the tools I found required a subscription.

Eventually, I discovered **yt-dlp**, a powerful tool that could do exactly what I needed. However, there was one problem: it was a command-line application. Every download required different commands and parameters, and remembering them was not always easy. Searching online every time I needed something was also time-consuming.

Then I had an idea:

**Why not turn this powerful command-line tool into a simple desktop application?**

That's how **YTDown** was born.

I started building a graphical application that makes downloading easier, without requiring users to remember commands or deal with complicated instructions.

I also decided to make it open-source because I believe useful tools should be accessible to everyone. Anyone can use it, explore its source code, report problems, suggest improvements, and contribute.

YTDown started as a personal solution, but I hope it becomes useful to many others.

---

## ✨ Features

|     | Feature                | What it does                                                                         |
| --- | ---------------------- | ------------------------------------------------------------------------------------ |
| 🖱️ | **No command line**    | Clean desktop UI for videos, audio and full playlists                                |
| 📦  | **All-in-one setup**   | Bundles `yt-dlp`, `FFmpeg` and `ffprobe`. No Python, Go or Node.js needed            |
| 🔍  | **Smart detection**    | Detects copied links from your clipboard and lists available qualities               |
| 📊  | **Live progress**      | Track *Video → Audio → Merging → Finalizing* with **Pause, Resume and Cancel**       |
| 🕘  | **History & settings** | Search past downloads, open files directly, remember your folder, format and quality |

---

## 🚀 Quick Start

Get running in **3 steps**:

| Step    | Action                                                                                                                    |
| ------- | ------------------------------------------------------------------------------------------------------------------------- |
| **1️⃣** | Go to the [**latest release**](https://github.com/apdiaziiiiz/YTDown/releases/latest) and download **`YTDown-Setup.exe`** |
| **2️⃣** | Double-click the installer and follow the instructions                                                                    |
| **3️⃣** | Launch **YTDown** from your Desktop shortcut or Start Menu 🎉                                                             |

> [!NOTE] Everything is included. You do **not** need to install `yt-dlp`, `FFmpeg` or `ffprobe` separately.

---

## 🛡️ Windows Security Warning

Windows Smart App Control may block YTDown because the application does not yet have a trusted digital signature.

To run YTDown, you may need to temporarily turn off Smart App Control.

> [!WARNING]
> **Important:** Turning off Smart App Control reduces Windows protection against potentially unsafe applications. Only proceed if you trust YTDown and have downloaded it from the official GitHub repository.


<details>
<summary><b>👉 Click here for the steps to temporarily turn off Smart App Control</b></summary>

1. Open **Windows Settings** and search for **Smart App Control**.
2. Open its settings and select **Off**.
3. Confirm by selecting **Yes** when prompted.

</details>

> [!IMPORTANT]
> **After installing YTDown:** You can check Windows Security to see whether Smart App Control can be turned back on. Availability may depend on your Windows configuration.



**Official download:** [YTDown GitHub Releases](https://github.com/apdiaziiiiz/YTDown/releases/latest)

---

## 🖥️ How to Use

### 1️⃣ Main Window

![YTDown Main Window](docs/screenshots/01-main-window.png)

| #  | Area                    | Description                                                                                      |
| -- | ----------------------- | ------------------------------------------------------------------------------------------------ |
| 🧭 | **Navigation**          | Switch between **Download**, **History**, **Settings** and **Tools**                             |
| 🔗 | **Paste URL & Analyze** | Paste a video or playlist link and click **Analyze**                                             |
| ⚙️ | **Options & Download**  | Choose **Video** or **Audio only**, pick quality and format, select a folder, click **Download** |
| 🟢 | **Tool status bar**     | Shows that `yt-dlp` and `FFmpeg` are ready, plus active, processing and failed counts            |

---

### 2️⃣ Analyze a Video or Playlist

![Video Analysis](docs/screenshots/02-video-analysis.png)

- 🔗 **Paste a link:** a single video or a full playlist.
- 🖼️ **Preview:** see the thumbnail, title, channel and duration (or the video list for playlists).
- 🎯 **Pick a quality:** click a detected quality (e.g. `1080p`, `720p`, `240p`) or keep **Best available**.
- 🎞️ **Choose a mode:**
  - **Video:** `MP4`, `MKV`, `WEBM`
  - **Audio only:** `MP3`, `M4A` and more

---

### 3️⃣ Monitor Download Progress

![Download Progress](docs/screenshots/03-download-progress.png)

- ▶️ Click **Download** (or **Download Selected / All** for playlists).
- ⏯️ **Pause, resume or cancel** at any time.
- 📈 Follow every stage with percentage, speed and ETA:

```text
⬇️ Downloading Video  →  🔊 Downloading Audio  →  🔧 Merging  →  ✅ Finalizing
```

---

### 4️⃣ Download History

![Download History](docs/screenshots/04-history.png)

- 🗂️ **Filter** by **All**, **Playlists**, **Videos**, **Completed** or **Failed**.
- 🔎 **Search** past downloads by title.
- 📂 **Open File** to play it, 🔁 **Download Again** on failed items, or 🧹 **Clear** entries.

---

### 5️⃣ Settings

![Settings Page](docs/screenshots/05-settings.png)

| Setting                          | What it controls                                                                    |
| -------------------------------- | ----------------------------------------------------------------------------------- |
| 📁 **Default save folder**       | Where files go (defaults to your `Downloads` folder)                                |
| 🎛️ **Mode, quality & format**   | Defaults used for every new download                                                |
| 🌗 **Theme**                     | `Light` or `Dark`                                                                   |
| ⚡ **Simultaneous downloads**     | How many downloads run at once                                                      |
| 🕘 **History retention**         | How long history is kept                                                            |
| 📋 **Clipboard Smart Detection** | **ON** by default to auto-detect copied links. Turn **OFF** for manual pasting only |

---

## 🛠️ Built With

[![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/) [![Wails](https://img.shields.io/badge/Wails-DF0000?style=for-the-badge)](https://wails.io/) [![React](https://img.shields.io/badge/React-20232A?style=for-the-badge&logo=react&logoColor=61DAFB)](https://react.dev/) [![Vite](https://img.shields.io/badge/Vite-646CFF?style=for-the-badge&logo=vite&logoColor=white)](https://vite.dev/) [![FFmpeg](https://img.shields.io/badge/FFmpeg-007808?style=for-the-badge&logo=ffmpeg&logoColor=white)](https://ffmpeg.org/) [![yt-dlp](https://img.shields.io/badge/yt--dlp-FF0000?style=for-the-badge&logo=youtube&logoColor=white)](https://github.com/yt-dlp/yt-dlp)

| Technology       | Purpose                              |
| ---------------- | ------------------------------------ |
| **Go**           | Application backend                  |
| **Wails**        | Desktop application framework        |
| **React + Vite** | User interface                       |
| **yt-dlp**       | Video, audio and playlist extraction |
| **FFmpeg**       | Video/audio processing and merging   |
| **FFprobe**      | Media information and inspection     |

---

## 🤝 Contributing

YTDown is open source and **contributions are welcome**! I built it while learning and improving my development skills. I tested it on several Windows computers, but there may still be bugs, so your feedback really helps.

**Ways to help:**

🐞 Report bugs  •  💡 Suggest features  •  🎨 Improve the UI  •  ⚡ Optimize performance  •  🔧 Fix issues  •  👀 Review the code

<details>
<summary><b>🐞 How to report a bug</b></summary>

1. Open the [GitHub Issues](https://github.com/apdiaziiiiz/YTDown/issues) page.
2. Click **New issue**.
3. Describe what happened.
4. Explain the steps that caused the problem.
5. Add screenshots or error messages if possible.

</details>

<details>
<summary><b>💻 How to contribute code</b></summary>

1. **Fork** the repository.
2. **Clone** your fork.
3. Create a new **branch**.
4. Make your changes.
5. **Test** your changes.
6. Submit a **Pull Request**.

</details>

### 📬 Contact

- **GitHub:** [@apdiaziiiiz](https://github.com/apdiaziiiiz)
- **Email:** [ziizoforlearning@gmail.com](mailto:ziizoforlearning@gmail.com)
- **Issues:** [Report a problem or suggest a feature](https://github.com/apdiaziiiiz/YTDown/issues)

---

## ⚖️ Legal Notice

> [!IMPORTANT]
> YTDown is a tool for downloading content **you have the right to download**, such as your own uploads, public-domain or Creative Commons content, or content where downloading is allowed. Many websites forbid downloading in their Terms of Service, and copyright laws differ by country. **You are responsible for how you use this software.**

---

## 📜 License

YTDown is open-source software. See the [LICENSE](LICENSE) file for details.

It uses third-party projects, including [yt-dlp](https://github.com/yt-dlp/yt-dlp) and [FFmpeg](https://ffmpeg.org/), which are distributed under their own licenses.

---

<div align="center">

**Made with ❤️ for everyone who wants a simpler way to download videos.**

If YTDown helps you, please consider giving it a ⭐ on [GitHub](https://github.com/apdiaziiiiz/YTDown)!

</div>