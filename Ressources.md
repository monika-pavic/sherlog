# Resources – Sherlog Keylogger Detector

This document collects useful resources for understanding, developing, and extending the keylogger detection system.

---

## Keylogger Fundamentals

- https://linuxsecurity.com/features/complete-guide-to-keylogging-in-linux-part-1  
- https://linuxsecurity.com/features/complete-guide-to-keylogging-in-linux-part-2
- https://linuxsecurity.com/features/complete-guide-to-keylogging-in-linux-part-3  

**Why this matters:**  
Explains how keyloggers work on Linux systems, especially how they access input devices like `/dev/input/event*`.

---

## Real Keylogger Implementations (Important)

### LogKeys (C implementation)
- https://github.com/kernc/logkeys  

**Why this matters:**  
A classic Linux keylogger that directly reads from `/dev/input/event*`.  
Shows how keyloggers interact with the Linux input subsystem. :contentReference[oaicite:0]{index=0}  

---

### Go Keylogger Example
- https://github.com/MarinX/keylogger  

**Why this matters:**  
A keylogger written in Go.  
Very useful for understanding how similar functionality can be implemented in your language.

---

### Minimal Keylogger Example
- https://gist.github.com/TriceHelix/de47ed38dcb4f7216b26291c47445d99  

**Why this matters:**  
Simple and short example to understand the core idea without complexity.

---

### E-Guard (Security Tool)
- https://github.com/aelder202/E-Guard  

**Why this matters:**  
Security-focused project that may include detection or monitoring techniques similar to your approach.

---

## Linux Input System

- https://www.kernel.org/doc/html/latest/input/input.html  
- https://linuxvox.com/blog/linux-how-to-show-event-of-devinputevent/#fundamental-concepts  

**Why this matters:**  
Describes how keyboard input is handled inside the Linux kernel and exposed to user space.

---

## Process & File Monitoring

### lsof (List Open Files)
- https://man7.org/linux/man-pages/man8/lsof.8.html  

**Why this matters:**  
Used to detect which processes access files such as:
- `/dev/input/event*` (keyboard)
- log files
- hidden files

---

### /proc Filesystem
- https://man7.org/linux/man-pages/man5/proc.5.html  

**Why this matters:**  
Provides access to process information:
- `/proc/<pid>/fd` → open files
- `/proc/<pid>/cmdline` → process command

---

## Network Monitoring

### ss (Socket Statistics)
- https://man7.org/linux/man-pages/man8/ss.8.html  
- https://www.sans.org/blog/linux-incident-response-using-ss-for-network-analysis/  

**Why this matters:**  
Helps identify:
- active connections
- processes communicating externally
- potential data exfiltration

---

## Linux Security & Forensics

- https://medium.com/@brsdncr/forensic-investigation-operations-complex-linux-forensics-analysis-e09cf9b4da04  

**Why this matters:**  
Shows how professionals analyze suspicious system behavior.

---

## Byte order
- https://www.yolinux.com/TUTORIALS/Endian-Byte-Order.html

**Why this matters:** 
- Different CPU architectures use different byte orders (e.g., x86 is Little Endian, some ARM systems can be Big or Little Endian).
- To correctly interpret binary data, you must know the byte order in which it is stored.
- Misinterpreting byte order can lead to incorrect values and hard-to-debug errors.

## Detection Strategy (Project Context)

Keylogger detection is based on **behavior analysis**, not just process names.

Typical suspicious pattern:

- Process reads keyboard input (`/dev/input/event*`)
- Process writes data to files (e.g. `/tmp`, hidden logs)
- Process sends data over network

Combining these signals increases detection accuracy.

---

## Notes

Add your own findings, useful commands, and insights here.


- encoding/binary in GO as help for Endianess