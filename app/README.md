# Moissanite Tuner: l'app

I dettagli del codice. Per cosa fa e come si prova, vedi il [README del progetto](../README.md).

## Provarlo

```bash
go run . sample/yafti.yml
```

`sample/yafti.yml` contiene solo script innocui. Il "Servizio di prova" crea e cancella
`/tmp/moissanite-tuner-demo`, così si vede lo stato cambiare.

## Il pad

| Pulsante (Xbox / PlayStation) | Cosa fa |
|---|---|
| Croce o stick sinistro ↑↓ | Muove il cursore; tenuto premuto, ripete |
| A / ✕ | Sceglie |
| B / ○ | Chiude il dialogo, o cancella la ricerca |
| LB RB / L1 R1 | Categoria precedente / successiva |
| X / □ | Va alla ricerca (in Gaming Mode apre la tastiera di Steam) |
| Y / △ | Attiva o disattiva "Avvia all'accesso" |

- I simboli compaiono solo dopo il primo comando dal pad, e seguono la famiglia del controller
  (Xbox, PlayStation, Nintendo).
- Il pad si legge solo mentre la finestra è in primo piano.
- Dopo A, B, X e Y bisogna rilasciare tutto prima che il pad risponda di nuovo. Così il pulsante che
  ha aperto un dialogo non agisce anche dentro il dialogo.

## Struttura

- `pad.go`: dai pulsanti ai comandi (ripetizione, rilascio obbligatorio, simboli) e lettura dei pad.
- `app.go`: navigazione, dialogo, script di stato (timeout di 3 s), terminale, avvio all'accesso.
- `view.go`: l'interfaccia.
- `config.go`: il `yafti.yml`.
- `settings.go`: la finestra Impostazioni (Generale, Aspetto con la dimensione dei pulsanti della
  finestra, Informazioni). Le impostazioni stanno in `~/.config/moissanite-tuner/state.json`.
- `look.go`, `elevation.go`, `platform.go`, `corners_*.go`, `keepabove_*.go`, `icons.go`: copiati da
  BlackBird Beauty.

## Test

```bash
go test ./...
SNAP_OUT=/tmp/tuner go test -run TestSnapshots -v .
```
