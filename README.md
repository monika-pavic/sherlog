# Sherlog – Keylogger Detector

## Description

Sherlog is a security-focused keylogger detection tool developed in Go, primarily for Linux systems.

The tool continuously monitors critical areas of the operating system to detect suspicious behavior related to keyloggers. Its goal is to identify threats early and prevent sensitive data such as passwords, messages, or banking information from being compromised.

Sherlog combines multiple detection strategies and evaluates them using a behavioral analysis approach instead of relying on a single indicator.

---

## Features

### Core Features
- Detection of simple keyloggers (root-based)
- Real-time user notifications
- Minimal Terminal User Interface (TUI)
- Linux-focused implementation
- Monitoring of keyboard input interfaces

### Extended Features (Planned)
- Detection of advanced keylogging techniques
- Risk scoring and correlation analysis
- Improved TUI or optional GUI
- Automatic response (e.g. terminating suspicious processes)
- Cross-platform support (Windows, macOS)

---

## Installation

### Requirements
- Go 1.20 or higher
- Linux operating system
- Root privileges (required for full functionality)

### Setup

```bash
git clone https://gitlab.mi.hdm-stuttgart.de/jf142/sherlog.git
cd sherlog
go run main.go
```

---

## Usage

Run the application:

```bash
go run main.go
```

Example output:

```text
Starting Sherlog...

Suspicious process detected:
process: keylogger_daemon
risk: HIGH

System secure (no threats detected)
```

---

## Architecture

The system is designed to be modular and extensible:

- Process monitoring module
- File system analysis module
- Network monitoring module
- Input monitoring module
- Central analysis engine
- Logging and notification system

---

## Roadmap

- Detection of advanced keylogging techniques
- Correlation and risk analysis of system metrics
- Improved user interface (TUI/GUI)
- Cross-platform support (Windows, macOS)
- Modular system extensions

---

## Authors and Acknowledgment

- Julian Beck  
- Ronaldo Da Ros  
- Polidefkis Dimoglidis  
- Sonja Ebel   
- Maya Palmer 
- Johannes Fischer  
- Monika Pavic  

Developed at Hochschule der Medien (HdM Stuttgart).

---


## Project Status

This project is currently under active development as part of a university project.

Future improvements and extensions are planned.