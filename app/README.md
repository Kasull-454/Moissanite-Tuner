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
| B / ○ | Chiude il dialogo, cancella la ricerca, o torna alle categorie dalle Impostazioni |
| LB RB / L1 R1 | Categoria precedente / successiva |
| X / □ | Va alla ricerca (in Gaming Mode apre la tastiera di Steam) |
| Y / △ | Attiva o disattiva "Avvia all'accesso" |

- I simboli compaiono solo dopo il primo comando dal pad, e seguono la famiglia del controller
  (Xbox, PlayStation, Nintendo).
- Il pad si legge solo mentre la finestra è in primo piano.
- Dopo A, B, X e Y bisogna rilasciare tutto prima che il pad risponda di nuovo. Così il pulsante che
  ha aperto un dialogo non agisce anche dentro il dialogo.

## Struttura

- `view.go`: la finestra, di kiriGO (`libchiyuki/kirigo`). Nel cassetto le categorie del config, poi
  Impostazioni e Informazioni; una pagina alla volta, con le schede delle azioni e il dialogo delle
  opzioni. Colori, stile (Breeze, Darkly, Aurora) e icone sono quelli di Plasma.
- `settings.go`: le pagine Impostazioni e Informazioni. La dimensione dei pulsanti della finestra si
  scrive in `~/.config/chiyukiappsrc`, nel gruppo `[App][moissanite-tuner]`, come per le altre app
  Chiyuki.
- `sidebar.go`: l'intestazione della barra laterale, come in StratoTanker: il logo della distribuzione
  (da `/etc/os-release`) la riduce alle icone e la riapre; la scelta resta in
  `~/.config/moissanite-tuner/state.json`.
- `pad.go`: dai pulsanti ai comandi (ripetizione, rilascio obbligatorio, simboli) e lettura dei pad.
- `app.go`: navigazione, dialogo, script di stato (timeout di 3 s), terminale, avvio all'accesso.
- `config.go`: il `yafti.yml`. In più di yafti accetta `icon:` per una categoria, un nome del tema
  di icone per il cassetto.

## Test

```bash
go test ./...
SNAP_OUT=/tmp/tuner go test -run TestSnapshots -v .
```
