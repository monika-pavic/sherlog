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