# Moissanite Tuner

*Regolazioni e script del sistema.* Un'app per Moissanite OS che raccoglie in un posto le ricette
`ujust` e gli script del sistema: si sfogliano per categoria, si cercano, e si lanciano nel
terminale o si accendono e spengono. Si usa con mouse, tastiera o **controller**.

È costruita con [MyGO](https://github.com/egoist/mygo) e con
[libchiyuki](https://github.com/Kasull-454/libchiyuki) e kiriGO, le sue estensioni per la piena
compatibilità con KDE Plasma.

> [!WARNING]
> **AI slop, per uso personale.** Il codice l'ha scritto quasi tutto un modello di intelligenza
> artificiale, seguendo le mie indicazioni. L'app è fatta per il mio PC (Fedora, KDE Plasma 6), è
> solo in italiano e non ha garanzie: niente supporto, niente roadmap, può cambiare o sparire.
> Se la usi, fallo a tuo rischio.

## Cosa fa

- **Legge un config nel formato di yafti** (`yafti.yml`): categorie, ognuna con le sue azioni.
  - Un'azione con solo `script` lo apre nel terminale.
  - Un'azione con `status_script` e `options` apre un dialogo: controlla lo stato senza terminale,
    poi mostra le opzioni con quella attuale evidenziata.
  - Lo stato si ricontrolla quando torni alla finestra, perché lo script nel terminale può averlo
    cambiato.
- **Ricerca** in tutte le categorie.
- **Controller** (Xbox, PlayStation, Nintendo, Steam Deck) letto con il plugin gamepad di MyGO,
  senza SDL: croce o stick per muoversi, A per scegliere, B per tornare indietro, LB/RB per le
  categorie, X per la ricerca, Y per l'avvio all'accesso. I simboli seguono il controller.
- **Avvia all'accesso**, e una pagina Impostazioni con la dimensione dei pulsanti della finestra.
- **Integrata in KDE Plasma** con libchiyuki e kiriGO:
  - **libchiyuki** legge le impostazioni di Plasma e disegna i pulsanti della finestra
    nell'ordine e sui lati scelti in Impostazioni di sistema, con la dimensione scelta in
    `chiyukiappsrc`, condivisa con le altre app Chiyuki;
  - **kiriGO** è il suo strato simil-Kirigami sopra l'interfaccia di MyGO: la finestra ha il
    cassetto globale con le categorie e le pagine come un'app Kirigami, nei colori dello schema di
    Plasma, con lo stile delle applicazioni (Breeze, Darkly o Aurora) e le icone del tema. Da
    stretta, il cassetto si apre dal pulsante menu.

## Provarlo

**Dai sorgenti** (Go 1.27, GTK 3 a runtime):

```bash
cd app
go run . sample/yafti.yml
```

Config di esempio in [`app/sample`](app/sample):

- `yafti.yml`: poche voci innocue, per provare il pad.
- `bazzite.yml`: le 102 voci del Bazzite Portal con gli script sostituiti da messaggi di prova.
- `moissanite.yml`: le ricette `ujust` di Moissanite OS (servono sull'immagine di Moissanite) e
  alcune di Aurora.

Senza argomenti l'app legge `/usr/share/yafti/yafti.yml`, come il Bazzite Portal.

## Struttura

- `app/`: l'app (Go, [MyGo](https://github.com/egoist/mygo)); dettagli in
  [`app/README.md`](app/README.md).
- `ANALISI-PRELIMINARE.md`: lo studio iniziale, cosa fa yafti-gtk e come portarlo in MyGO.

## Riconoscimenti

- [yafti-gtk](https://github.com/ublue-os/yafti-gtk) (Universal Blue, GPL-3.0): l'idea e il formato
  del config. Moissanite Tuner è scritto da zero e non contiene il suo codice.
- [Bazzite](https://github.com/ublue-os/bazzite) (Apache-2.0): titoli e descrizioni di
  `app/sample/bazzite.yml`, presi dal suo `yafti.yml`.

Licenza [MIT](LICENSE) per il codice.
