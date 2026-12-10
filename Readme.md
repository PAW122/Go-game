# Go Game

## Uruchamianie na Windows

Polecenia uruchamiaj z katalogu repozytorium. Klient i edytor wczytują pliki z `assets/` oraz korzystają z dołączonej biblioteki `raylib.dll` na Windows x64.

```powershell
$env:CGO_ENABLED = "0"
go run .
go run . -no-music
go run . -editor
```

Domyślnie poruszasz się klawiszami WASD lub strzałkami. `Q` otwiera ekwipunek, a `P` pauzuje lub wznawia muzykę lokalnie. Pod `Esc` → **Settings** zmienisz klawisze i głośność. W zakładce **UI** możesz zaznaczyć **Show FPS**. Gra zapisuje ustawienia przy wyjściu, na Windows w `%APPDATA%\Go-game\settings.json`.

Flaga `-no-music` wyłącza muzykę na czas danego uruchomienia. Działa również z `-join` i w skrypcie `scripts\multiplayer.bat -no-music`.

## Wyspa lobby

Gracz zaczyna na wyspie, od strony południowego pomostu. Podejdź do obiektu i naciśnij `E`.

- **Start Game** na północy otwiera loch. Po wybraniu **Start run** serwer zakłada sesję dla samotnego gracza albo przenosi do lochu wspólne lobby. Gdy gracz jest offline, gra uruchamia prywatny serwer lokalny.
- **Mailbox** po lewej otwiera listy od twórców. Treść listów zmienisz w `assets/lobby/notices.json`.
- **Invite to Lobby** po prawej otwiera listę graczy online. Wybierz gracza i kliknij **Invite**. Drugi gracz otwiera `Q` → globus i akceptuje zaproszenie. Od tego momentu obaj widzą się na wspólnej wyspie, a `/` otwiera czat. `Enter` wysyła wiadomość jako chmurkę nad postacią.

Źródło animacji portalu i paczki do rozbudowy wyspy znajdują się w [notatce o assetach lobby](_docs/lobby_assets.md).

## Loch

Serwer losuje seed i generuje każde piętro z połączonych pomieszczeń i korytarzy. Rozmieszcza też slimy i szkielety w wybranych pokojach. Większe pokoje mieszczą więcej przeciwników, a wejście, wyjście i korytarze są wolne. Wszyscy gracze w sesji dostają tę samą mapę i pozycje przeciwników. Przy portalu **Next floor** naciśnij `E`, aby przejść na kolejne piętro. We wspólnej sesji portal otwiera host. Aby wrócić na wyspę, wybierz **Leave lobby** w zakładce Multiplayer.

## Multiplayer

Uruchom samodzielny serwer, a następnie dwie instancje gry. Domyślna konfiguracja korzysta z `127.0.0.1:3000`.

```powershell
go run ./cmd/server
go run . -name Alice -no-music
go run . -name Bob -no-music
```

Uruchom te polecenia w osobnych terminalach albo użyj `scripts\multiplayer.bat -no-music`. Gra automatycznie próbuje połączyć się z serwerem. Menu globusa pokazuje graczy online i zaproszenia. Sekcja **Connection** pozwala zmienić adres, port i hasło lub przejść w tryb offline.

Do testów na dwóch komputerach ustaw `Bind` w `config/server.json` na prywatny adres komputera z serwerem i podaj ten sam adres klientowi. Gra inicjuje połączenia wychodzące, a port nasłuchujący otwiera tylko proces serwera. Windows może zapytać o dostęp do sieci prywatnej przy nasłuchu na adresie LAN.

```powershell
go run . -ip 192.168.1.20 -port 3000 -password password -name Bob
```

`MaxPlayers` określa łączną pojemność serwera. Osobne sesje powstają po przyjęciu zaproszeń lub rozpoczęciu lochu w pojedynkę. Serwer synchronizuje przejścia między mapami, pozycje, fazę animacji i zegar muzyki. Po przerwaniu połączenia klient ponawia próbę, a serwer zachowuje miejsce gracza przez około 50 sekund. Czat, ruch i zmiany map są widoczne w ramach danej sesji.

Opcja `-config ścieżka/do/pliku.json` wskazuje alternatywną konfigurację serwera. Jeśli domyślnego pliku brakuje, serwer sprawdza wcześniejszy `game_config.json`. Jeśli serwer ma puste hasło, podaj klientowi `-password=""`. Do testów sieciowych używaj zaufanego LAN, gdzie połączenie biegnie przez lokalny WebSocket.

## Układ repozytorium

| Ścieżka | Zawartość |
| --- | --- |
| `main.go`, `cmd/server/` | Punkty wejścia gry i samodzielnego serwera |
| `internal/client/`, `internal/ui/` | Pętla gry, sterowanie, rysowanie i interfejs |
| `internal/controls/` | Domyślne i własne przypisania klawiszy |
| `internal/mapeditor/`, `internal/worldmap/` | Edytor oraz odczyt map |
| `server/`, `internal/gameclient/`, `internal/protocol/`, `internal/invite/` | Serwer, klient WebSocket, format wiadomości i kody zaproszeń |
| `internal/assetsmanager/`, `internal/player/`, `internal/interactions/` | Tekstury i animacje, statystyki, interakcje |
| `assets/`, `maps/`, `config/` | Grafika i audio, mapy oraz konfiguracja serwera |

Na Windows uruchom `go test ./...` i `go vet ./...`. Na Linuksie możesz sprawdzić części działające bez raylib poleceniem `go test -race ./cmd/server ./server ./internal/gameclient ./internal/invite ./internal/worldmap`.

## Format mapy

Pierwszy wiersz zawiera szerokość i wysokość. Każda warstwa ma podaną liczbę wierszy i kolumn. Warstwy graficzne są rysowane w kolejności z pliku. `00` oznacza pusty kafelek, `gNN` kafelek trawy, `cNN` kafelek ze sprite'a skrzyni, a `lNN` kafelek z atlasu lobby. Numery kafelków zaczynają się od `01`. Ostatnia warstwa zawiera kolizje, gdzie `#` oznacza pole zablokowane, a `@` pole dostępne.

Projekt korzysta z biblioteki raylib-go i grafiki z pakietu Sprout Lands. [raylib-go](https://github.com/gen2brain/raylib-go), [Sprout Lands Asset Pack](https://cupnooble.itch.io/sprout-lands-asset-pack).

## Plany rozwoju

1. itemy
    + scrolowalny pasek itemów bez wchodzenia w eq
    + lista objektów/structow z danymi itemów (assetFile, name, size it)
        > tak żeby można było je użyć w eq,postać mogła je trzymać itp
        > można było pobrać ich dane z nazwy np GetItemData(<name>)

    + na tej liście mozna też zrobić te stronkę z itemList w Book.
    + udostępnianie danych
        > ma posiadać swoje zmienne lokalne zamiast globalnych
        > ma udostęniać je funkcjami np GetSelectedItem()

* warstwa np dla dachy która jest wyśwetlana tylko gdy gracza pod nią nie ma

* jak user będzie miał w ręce bron i kliknie lewy myszy to odpala się animacja
    + tworzony jest box (range ataku broni w danym kierunku) sprawdzający czy będzie mial kolizję z czymś co można atakować
        > jeżeli tak to zada obrażenia

### Map creator

1. lista plików textór
2. jak wybierzemy plik to lista bloków
3. na ekranie wyświtlany grid
4. kliknięcie z wybranym blokiem kładzie go
5. na podstawie id bloktów jest generowana mapa

### Gameplay
może coś pod styl albiona?
dungerony, mapy, pve, pvp

drzewka umiejek
gildie
opcje zarabiania:
farmy,
zbieractwo,
kraftowanie,
zlecenia od graczy,
zabijanie mobow,

### Sklep
- waluta premium,
- skiny (własne / przedmiotow)
    > mozna kupić skina który będzie dostępny na danym itemie ale jak dropniesz item to zniknie skin
    (tylko osoba płacąca go używa (nie przypisuje się do itemu))
        > opcja przypisania takiego skina do konkretnego itemu, ale wtedy znikaa z eq gracza i przypisany jest do itema
    
    > 2 rodzaj skina który jest przypisany do przedmiotu (taki item może mieć wartość runkową na steam)
    
- txtPacki zmieniające wygląd mapy

### Community content
- opcja kupienia/wynajmu własnego serwera gdzie właściciel może wgrywać swoje pluginy (lua albo dll)
- opcja tworzenia pluginów do serwerów
- market:
    + zrobić opcję sprzedawania/handlu itemami
    + pozowlić graczą wystawiać itemy na sprzedaż
