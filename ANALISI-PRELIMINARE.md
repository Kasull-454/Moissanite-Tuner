# Moissanite Tuner: analisi preliminare

Domanda: si può rifare yafti-gtk (il "Bazzite Portal") in Go con MyGO, nello stesso stile Chiyuki di
SiC-tty e BlackBird Beauty?

**Risposta breve: sì.** MyGO 0.7.3 ha già tutto quello che serve, compreso il supporto ai controller.
Non c'è nessuno scoglio tecnico. Il lavoro vero è disegnare l'interfaccia, non portare il codice.

## Cos'è yafti-gtk

Un solo file Python, `yafti_gtk.py` (1430 righe), con GTK4/PyGObject, PyYAML e SDL3 caricato via ctypes.

- Legge un `yafti.yml`: **schede** (`screens`), e in ogni scheda delle **azioni**.
- **Azione semplice** (`script`): apre il comando nel terminale con `xdg-terminal-exec … bash -lc`.
- **Azione gestita** (`status_script` + `options`): apre una finestra modale. Lancia lo script di stato
  senza terminale (con un timeout), poi mostra i pulsanti delle opzioni ed evidenzia quella che
  corrisponde allo stato (es. `enable`/`disable`).
- **Stato in lista**: accanto a ogni azione gestita compare "⏳ Checking…", poi lo stato. Si rilegge
  quando la finestra torna in primo piano, perché lo script nel terminale può averlo cambiato.
- **Ricerca** in tutte le azioni, con un pannello di risultati al posto delle schede.
- Interruttore **"Avvia all'accesso"**: scrive un `.desktop` in `~/.config/autostart`.
- **Controller** via SDL3: d-pad/stick per muoversi, A per scegliere, B per tornare indietro,
  LB/RB per cambiare scheda, X per la ricerca (apre la tastiera di Steam), Y per l'avvio all'accesso.
  I simboli dei pulsanti compaiono quando si usa il pad.
- Colore d'accento letto dal portale XDG.

Circa metà del file è la gestione del controller e del focus. La logica dell'app è piccola.

## Dove va ogni pezzo in MyGO

| yafti-gtk | MyGO / stile Chiyuki | Note |
|---|---|---|
| Gtk.Window + Adw | `mygo.App` + `newWindow` (corners_linux.go), `windowBody`, `header` con `windowControls` | Si riusano dalle app esistenti |
| StackSwitcher (schede in alto) | Barra laterale come `recipePane`/`ctxRow` di BlackBird, oppure `ui.Tabs` | La barra laterale è più "Chiyuki" e regge più categorie |
| Pulsante-azione in un Frame | `ui.ButtonBase` + `raised`/`face` (elevation.go), titolo + descrizione + chip di stato | |
| SearchEntry + pagina risultati | `ui.SearchField` nell'header, come in BlackBird | |
| Modale con opzioni | `ui.Modal(c, &open, …)` + `button`/`sizedButtonAt` | Opzione attiva = `primary` |
| `subprocess.run` dello stato (timeout) | `exec.CommandContext` in una goroutine, poi aggiornamento sul thread principale | Stesso schema del calcolo del peso in BlackBird |
| `xdg-terminal-exec` | `exec.Command("xdg-terminal-exec", …)` | Su KDE c'è già; Konsole come ripiego |
| Autostart scritto a mano | `mygo.App.SetOpenAtLogin(bool)` / `OpenAtLogin()` | Già pronto |
| Colore d'accento dal portale | Tavolozza Chiyuki (look.go, tono 315) | Si perde l'accento di sistema, ma è voluto |
| Errori GTK | `c.Toast` / modale di errore | |
| Avvio singolo | `RequestSingleInstanceLock` + `OnSecondInstance` | Come in main.go di BlackBird |
| SDL3 via ctypes | `github.com/egoist/mygo/plugins/game/gamepad` (evdev, Go puro) | **Non serve più SDL3** |
| Focus del controller | `Focusable`/`FocusRing`/`Handle.Focus` + un indice "elemento attivo" nostro | Il punto da verificare (vedi sotto) |
| Pagina `ujust` di Steam per la tastiera | `steam -ifrunning steam://open/keyboard` | Uguale |

Dipendenza nuova: `gopkg.in/yaml.v3`, per leggere il `yafti.yml`.

## Punti da verificare prima di partire

1. **Navigazione col controller.** Il plugin gamepad legge i pulsanti ma non muove il focus da solo.
   Serve una piccola macchina a stati (scheda, riga, modale aperta) che traduce i pulsanti in "su/giù/
   scegli/indietro" e disegna l'evidenziazione. Il modo più semplice è un indice nostro, invece del
   focus da tastiera, con `Handle.Focus` solo per lo scorrimento. Va provato con un prototipo.
2. **Pad solo con la finestra attiva.** evdev legge anche quando l'app è in secondo piano. Va
   controllato `Focused()` della finestra, come fa yafti col suo "context".
3. **Permessi evdev.** logind dà `/dev/input/event*` all'utente al posto (uaccess). In Gaming Mode
   Steam espone il suo pad virtuale (Xbox): il plugin lo gestisce già (BTN_X/BTN_Y invertiti).
4. **Formato del config.** Conviene restare compatibili con `yafti.yml` (stesse chiavi), così si
   riusano i config di Bazzite/ublue. Possibili aggiunte nostre: `icon` per azione/scheda e
   `confirm` per le azioni pericolose.
5. **Licenza.** yafti-gtk è **GPL-3.0**. Se si traduce il suo codice riga per riga in Go, è
   un'opera derivata e Moissanite Tuner dovrà essere GPL-3.0 anche lui. Se lo si riscrive da zero
   prendendo solo il comportamento e il formato del `yafti.yml`, la licenza resta libera. In ogni
   caso va citato nella pagina Informazioni. Il config di Bazzite sta in un altro repo: la sua
   licenza è da controllare prima di copiarlo.

## Codice condiviso

I file "Chiyuki" sono copiati tra SiC-tty e BlackBird Beauty e stanno già divergendo:

| File | Differenze SiC-tty ↔ BlackBird |
|---|---|
| elevation.go | 2 righe |
| corners_linux.go | 8 righe |
| keepabove_linux.go | 4 righe |
| icons.go | 73 righe |
| platform.go | 81 righe |
| settings.go | 703 righe (pagine diverse) |

Con una terza app conviene estrarli in un modulo comune (es. `chiyuki-ui`: palette/look, elevation,
platform, corners, keepabove, scheletro della finestra Impostazioni) e usarlo con `replace` in
`go.mod`. Non è obbligatorio per partire: si può copiare da BlackBird, che è la versione più recente,
ed estrarre dopo.

## Struttura proposta

```
Moissanite Tuner/
  app/
    main.go          avvio, istanza singola, finestra
    app.go           stato, config YAML, esecuzione degli script
    view.go          header + ricerca, barra delle categorie, lista delle azioni
    action.go        modale delle opzioni e stato
    pad.go           controller → comandi (plugin gamepad)
    settings.go      Impostazioni: avvio all'accesso, percorso del config, Informazioni
    look.go elevation.go platform.go corners_*.go keepabove_*.go icons.go   (da BlackBird)
    mygo.json        slug "moissanite-tuner", id "dev.moissanite.tuner"
  yafti-gtk/         sorgente originale, come riferimento
```

## Stima

- Riusato dalle app esistenti: circa 1000 righe (aspetto, finestra, impostazioni).
- Nuovo: circa 800–1100 righe. Config ed esecuzione ~250, interfaccia ~400, modale ~150,
  controller ~200.
- Fasi:
  1. Config, lista, ricerca, lancio nel terminale.
  2. Modale con stato e opzioni, aggiornamento quando la finestra torna attiva.
  3. Impostazioni e avvio all'accesso.
  4. Controller.
  5. Pacchetto e voce di menu.

La parte più incerta è la 4. Le altre seguono schemi già usati in BlackBird Beauty.
