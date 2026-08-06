# 1 Einleitung
was muss da rein?
# 2.1. Bibliotheken und Frameworks
- **`github.com/spf13/cobra`**  oder **`github.com/urfave/cli/v3`** Beides zur Erstellung der Kommandozeilenschnittstelle (CLI), welches Framework wurde verwendet?
- Passt tabellenform?

# 3. Systemarchitektur
- reicht bei Komponentenübersicht nur aufzählung? -> Genaue erklärung dann bei 4. JA
- was genau bei Komponentenübersicht? 5 hauptkomponenten scanner, collectors, analyser, benachrichtigung, tui, aber auch: checks? Core? (wo alles zusammenkommt), aggregator? scoring? helpers? 
- Aggregator??
- checks und scoring?? Auch reihenfolge wichtig 


# 4.1. Scanner
- grundsätzlich reihenfolge:
- erst scanner -> Collector (immer?? Optional??) -> analyser -> scoring oder checks??? -> Notification
# 4.2. Collector
- Welcher collector wird von was verwendet?
- netzwerk: dev/input, graphical
- Files: 
- psinfo: 


## Systemd
systemd ist dafür gedacht, dass sherlog quasi wie systemctl nginx auch gestartet werden kann
man braucht .service datei, in der sowas wie au sjulians nachricht steht (zB Pfade zur Binary)
binary builden und nach /otp kopieren
sherlog binary sitzt dann bei /otp, dieser pfad muss in service datei stehen

- Service datei für sherlog schreiben (und evtl notification-client schreiben)
-> erstmal textdatei mit sherlog.service ins repo

- systemctl befehle um zu starten/stoppen/restart/status
- builden und die binaries auf gitlap bei releases hochladen 


