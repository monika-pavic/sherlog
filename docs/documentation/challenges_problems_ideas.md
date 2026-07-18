# Challenges:

- ebpf!!!
- learn go
- Linux
- Wie die input events funktionieren/ veararbeitung unter Linux
- Betreibsysteme und Prozessanalyse
- Nicht viele Quellen
- VM



# Problems

- Graphical
    - keine zufällige Quelle für PIDs eBPF, aber nur neue registrierte nach Start
- File Read nur mit Tracking möglich
- Berechtigung von Socket (Notification)
- Keymappings vom Keycodes (Layout)
- Nicht alles über Userspace scannbar
- Pattern können (immer) umgangen werden. Nur einfache werden erkannt (exponentiäl Aufwand zu Komplexität)



# Ideas

- Microkernel (async go routines)
- Sigmoid Analyzer
- Prozess klar (NICHT!)
- Die gesammelte Daten können nicht persistent gespeichert werden, da man nur Name hat (pid ändert sich); Whitelist wird aber persistent gespeichert
- Wayland Support (nicht realistisch/relevant)
- Advanced X11 Analyse (see Ticket #32)
- Kernel Phasen Arhitektur sehr anspruchsvoll
- Detector für Win/MAC