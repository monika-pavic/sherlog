# Dokumentation

## Muss Kriterien
### Diese Funktionen bilden die Grundlage des Systems und müssen vollständig implementiert werden:
- Erkennung einfacher Keylogger 
Detektion von weniger komplexen, root-basierten Keyloggern, die direkt auf dev input oder ähnliche Eingabeschnittstellen zugreifen.
- Benachrichtugung bei Erkennung
Sofortige Warnung des Users bei verdächtiger Aktivität 
- Minimale TUI 
Einfache Darstellung des Systemstatus und erkannter Bedrohungen im Terminal.
- Linux-Fokus
Entwicklung und Betrieb primär für Linux 
- Erkennung von Tastatureingaben (Input Monitoring)
Überwachung von Input-Schnittstellen zur Identifikation möglicher Keylogging-Aktivität.

## Kann Kriterien
### Diese Funktionen erweitern das System und erhöhen Sicherheit, Stabilität und Benutzerfreundlichkeit:
- Erkennung komplexerer Keylogger 
Erweiterte Analyse für fortgeschrittene oder versteckte Keylogger-Methoden.
- Erweiterte Zusammenhangsanalyse von Metriken und Risikobewertung.
Eindeutigkeit über die Ausführung eines Keyloggers
- Verbesserte TUI / GUI 
Modernere Terminal-Oberfläche oder optionale grafische Benutzeroberfläche.
- Prozessreaktion (Kill / Fix)
Optionales Beenden oder Behandeln verdächtiger Prozesse.
- Benachrichtigung mit Risikoeinschätzung.
- Windows & macOS Support 
Portierung auf andere Betriebssysteme als langfristige Erweiterung.