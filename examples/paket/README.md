# Contoh Proyek Package Manager

Direktori ini adalah contoh proyek yang memakai dependensi lokal.

```bash
idn paket pasang
idn run main.idn
```

Keluaran:

```text
Halo dari paket, IDN!
Hasil 6 * 7: 42
```

`idn paket pasang` membuat `idn.lock` dan `.idn/paket/pustaka/`. Keduanya merupakan hasil instalasi lokal dan tidak perlu di-commit.
