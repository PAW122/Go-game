# Go Game

## Uruchamianie na Windows

Polecenia uruchamiaj z katalogu repozytorium. Klient i edytor wczytują pliki z `assets/` oraz korzystają z dołączonej biblioteki `raylib.dll` na Windows x64.

```powershell
$env:CGO_ENABLED = "0"
go run .
go run . -no-music
go run . -editor
```

Domyślnie poruszasz się klawiszami WASD lub strzałkami. `Q` otwiera ekwipunek, a `P` pauzuje lub wznawia muzykę lokalnie. `Esc` otwiera menu i pauzuje grę w sesji jednoosobowej. W drużynie rozgrywka toczy się dalej, gdy masz otwarte menu. Pod **Settings** zmienisz klawisze i głośność. W zakładce **UI** możesz zaznaczyć **Show FPS**. Gra zapisuje ustawienia przy wyjściu, na Windows w `%APPDATA%\Go-game\settings.json`.

Flaga `-no-music` wyłącza muzykę na czas danego uruchomienia. Działa również z `-join` i w skrypcie `scripts\multiplayer.bat -no-music`.

`F8` otwiera podgląd atlasów i animacji w trakcie gry. Jeśli masz już przypisany `F8`, użyj `Ctrl+F8`. Wybierz zasób, animację lub pojedynczą klatkę, żeby sprawdzić jej wycinek w atlasie, punkt obrotu i punkt chwytu. `Esc` lub `F8` zamyka podgląd. W lochu solo podgląd pauzuje rozgrywkę.

Gra używa widoku 2.5D na wyspie, mapie treningowej i wszystkich piętrach lochu. Krawędzie podłogi są równoległe do osi ekranu, a `WASD` i strzałki dają tę samą prędkość w każdym kierunku.

Pod `Q` w zakładce **Encyclopedia** znajdziesz przeciwników, którym zadałeś ostatni cios, oraz przedmioty, które choć raz trafiły do twojego wyposażenia. Wybierz wpis, aby przeczytać opis i sprawdzić statystyki przedmiotu. Gra zapisuje odkrycia od razu w lokalnym profilu gracza. Używaj tej samej wartości `-name`, aby wrócić do swoich wpisów.

## Wyspa lobby

Gracz zaczyna na wyspie, od strony południowego pomostu. Podejdź do obiektu i naciśnij `E`.

- **Start Game** na północy otwiera loch. Po wybraniu **Start run** serwer zakłada sesję dla samotnego gracza albo przenosi do lochu wspólne lobby. Gdy gracz jest offline, gra uruchamia prywatny serwer lokalny.
- **Mailbox** po lewej otwiera listy od twórców. Treść listów zmienisz w `assets/lobby/notices.json`.
- **Invite to Lobby** po prawej otwiera listę graczy online. Wybierz gracza i kliknij **Invite**. Drugi gracz otwiera `Q` → globus i akceptuje zaproszenie. Od tego momentu obaj widzą się na wspólnej wyspie, a `/` otwiera czat. `Enter` wysyła wiadomość jako chmurkę nad postacią.

Źródło animacji portalu i paczki do rozbudowy wyspy znajdują się w [notatce o assetach lobby](_docs/lobby_assets.md).

## Loch

Serwer losuje seed dla każdego piętra i generuje mapę 96×96 kafelków. Na nieparzystych piętrach tworzy klasyczne lochy z pokojami o bokach 17–20 kafelków i korytarzami szerokimi na 5 kafelków. Na parzystych piętrach drużyna trafia do podziemi zamku z 11 komnatami. Szerokie galerie łączą boczne komnaty i pozwalają obejść salę kolumnową kilkoma drogami. Sala kolumnowa ma większą załogę od pozostałych sal bojowych.

Minimapa w lewym górnym rogu odsłania sale po wejściu, a korytarze w miarę przechodzenia. Klawisz `M` przełącza kolejno widok zwykły, półprzezroczysty i ukryty. Każdy gracz odkrywa mapę osobno, a po pokonaniu ostatniego przeciwnika minimapa odsłania całe piętro i wyjście wszystkim graczom. Nowe piętro zaczyna się z własną mapą.

Serwer dobiera liczbę przeciwników do wielkości drużyny i numeru piętra, do 128 przeciwników na mapie. Każde kolejne piętro dodaje przeciwnikom 20% bazowego HP i 10% bazowych obrażeń oraz siły leczenia. Prędkość ruchu rośnie o 3% wartości bazowej na piętro, maksymalnie o 30%. Przeciwnicy zaczynają w głębi sal bojowych. Wszyscy gracze w sesji dostają ten sam układ i pozycje przeciwników. Przy portalu **Next floor** naciśnij `E`, aby przejść na kolejne piętro. We wspólnej sesji portal otwiera host, a po jego śmierci może go otworzyć każdy żywy członek drużyny. Aby wrócić na wyspę, wybierz **Leave lobby** w zakładce Multiplayer.

W pomieszczeniach pojawiają się proste ścianki ze skrzynek, narożniki w kształcie litery L i prostokątne osłony. Można je rozbić bronią białą albo pociskami. Całe skrzynki blokują przejście, strzały i pole widzenia przeciwników.

W salach bojowych mogą pojawić się koryta z wodą i płyty z kolcami. Wodę trzeba obejść, a pociski przelatują nad nią. Płyta rozjaśnia się na pomarańczowo przed wysunięciem kolców. Przebiegnij po niej, gdy kolce są schowane. Wysunięte kolce zadają 10 punktów obrażeń.

Przeciwnik wykrywa widocznego gracza z odległości do 16 kafelków po wejściu gracza do jego sali. Po utracie gracza z oczu sprawdza jego ostatnią zapamiętaną pozycję, a potem patroluje swoją salę. W `Esc` → **Settings** → **UI** włącz **Show enemy paths**, aby zobaczyć trasy przeciwników, lub **Show enemy levels**, aby wyświetlić poziomy nad ich paskami życia.

Drzwi sali z przeciwnikami zamykają się po wejściu gracza i otwierają po pokonaniu jej załogi. Przejdź przez bramę, zanim zaatakujesz przeciwników w środku. Brama zatrzymuje cięcia i pociski graczy również wtedy, gdy jest otwarta. Aby użyć portalu, drużyna musi oczyścić co najmniej jedną salę i dokończyć aktywne walki.

Łucznicy zatrzymują się w zasięgu 12 kafelków, napinają łuk i wypuszczają strzałę. Strzelba wypuszcza wachlarz siedmiu wolnych śrucin. Snajper pokazuje ładowanie laserem, na krótko blokuje cel i strzela szybkim pociskiem. Ściany, skrzynki i zamknięte drzwi zatrzymują wrogie pociski.

Pistoleciarz oddaje pojedyncze, powolne strzały. Mag leczący chowa się za innymi przeciwnikami i przywraca im życie z bliska. Mag meteorytów oznacza miejsce trafienia na ziemi, a po chwili meteoryt uderza i wybucha. Wrogowie walczący wręcz wykonują zamach przed uderzeniem, dając szansę na unik.

Pokonani przeciwnicy upuszczają od dwóch do czterech monet. Monety lecą do najbliższego żywego gracza w promieniu czterech kafelków, jeśli nic ich od niego nie odgradza. Saldo widać nad paskami HP i armora. Zebrane monety przechodzą na kolejne piętra tej samej wyprawy.

Na niektórych piętrach spotkasz handlarza przy straganie. Podejdź do niego i naciśnij `E`. Mikstura kosztuje 10 monet, włócznia 25, a kusza 32. Włócznia trafia do slotu `2`, kusza do slotu `3`, a poprzedni przedmiot z tego slotu ląduje przy straganie.

Zwykła skrzynia po otwarciu wyrzuca na ziemię 8 monet, miksturę i losową broń. Podejdź do przedmiotu, wybierz slot i naciśnij `E`, aby wymienić wyposażenie tego slotu na znalezisko. Poprzedni przedmiot zostaje na ziemi. Mikstury łączą się w jeden stos. Każda skrzynia ma 5% szans na mimika, który ruszy w pościg po jej otwarciu i może opuścić komnatę.

W wybranych salach walka ma dwie lub trzy fale. Po pokonaniu grupy pojawia się następna, a drzwi otwierają się po ostatniej fali. Numer fali jest widoczny podczas walki.

W lochu przewijaj kółkiem myszy albo użyj klawiszy `1`–`6`, aby wybrać siekierę, miecz, łuk, pistolet, karabin lub miksturę. Lewy przycisk myszy atakuje w kierunku celownika albo wypija wybraną miksturę. Przytrzymaj go, aby strzelać seriami z karabinu. Wypełnienie slotu pokazuje czas do kolejnego ataku. Paski nad przeciwnikami pokazują ich pozostałe życie.

Siekiera ma zasięg 52 pikseli i szerszy zamach. Miecz sięga 60 pikseli. Podświetlony obszar pokazuje, gdzie cięcie może trafić przeciwnika. Ściany, skrzynki i zamknięte drzwi przycinają ten obszar.

Łuk wypuszcza strzałę po puszczeniu lewego przycisku myszy. Obrażenia rosną od 10 przy natychmiastowym strzale do 28 po pełnym napięciu w 0,8 sekundy. Wskaźnik przy postaci pokazuje napięcie. Strzały oraz pociski z pistoletu i karabinu mają czas lotu, a ściany je zatrzymują.

Rozpoczynasz wyprawę ze 100 HP, 25 armora i trzema miksturami. Armor przyjmuje obrażenia jako pierwszy i po 3 sekundach bez trafienia odnawia się po 5 punktów na sekundę. Mikstura przywraca do 35 HP. HP, wyposażenie i zapas mikstur przechodzą na kolejne piętra. Po śmierci latasz jako duch przez ściany, skrzynki i drzwi. Możesz oglądać loch i pozostałych przeciwników. Walka i interakcje z obiektami są dostępne dla żywych graczy. Wybierz `Esc` → **Return to Lobby**, aby wrócić na wyspę.

## Multiplayer

Uruchom samodzielny serwer, a następnie dwie instancje gry. Domyślna konfiguracja korzysta z `127.0.0.1:3000`. Przy łączeniu klient sprawdza zgodność wersji protokołu. Jeśli wersje się różnią, menu połączenia wskazuje, którą stronę zaktualizować.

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
| `engine/` | Osobny moduł Go z pętlą klatek, atlasami, animacjami, rysowaniem sprite'ów i inspektorem |
| `internal/player/`, `internal/interactions/` | Statystyki i interakcje |
| `assets/`, `maps/`, `config/` | Grafika i audio, mapy oraz konfiguracja serwera |

Na Windows uruchom `go test ./... ./engine/...` i `go vet ./... ./engine/...`. Na Linuksie możesz sprawdzić części działające bez raylib poleceniem `go test -race ./cmd/server ./server ./internal/gameclient ./internal/invite ./internal/worldmap`.

## Silnik gry

Moduł `github.com/PAW122/Go-game/engine` udostępnia trzy pakiety.

- `loop` prowadzi pętlę w otwartym oknie Raylib, wywołuje aktualizację i rysowanie oraz ustawia domyślny limit 60 FPS. Aplikacja dostaje znacznik czasu bieżącej klatki (`Now`), długość poprzedniej klatki (`Delta`) i czas od startu pętli (`Elapsed`). Ten sam kod obsługuje grę, edytor map i przykład.
- `sprite` wybiera klatki na podstawie upływu czasu, rysuje je i udostępnia `Playback` do odtwarzania, pauzy oraz ręcznego przewijania. Aplikacja dostarcza tekstury, klatki i punkty chwytu.
- `inspector` pokazuje i odtwarza atlasy. W Go-game skrót `F8` oraz pauza solo są obsługiwane przez klienta gry.

Z katalogu głównego uruchom przykład silnika, który tworzy własny atlas i odtwarza animację:

```powershell
$env:CGO_ENABLED = "0"
$env:Path = "$(Get-Location);$env:Path"
go run ./engine/examples/sprites
```

`go.work` łączy oba moduły w repozytorium. Dopóki silnik jest używany lokalnie, główny `go.mod` wskazuje na `./engine` także przy wyłączonym workspace. Aby użyć lokalnego silnika w innym projekcie, zaimportuj `github.com/PAW122/Go-game/engine/sprite` lub `github.com/PAW122/Go-game/engine/inspector`, a w jego katalogu uruchom:

```powershell
go mod edit -require=github.com/PAW122/Go-game/engine@v0.0.0
go mod edit "-replace=github.com/PAW122/Go-game/engine=F:/GitHub/Go-game/engine"
go mod tidy
```

W wydaniu modułu z podkatalogu tag ma format `engine/v0.1.0`. Po opublikowaniu takiego wydania projekt może przypiąć `v0.1.0` i usunąć lokalny `replace`. Gra i przykład korzystają z Raylib, więc na Windows potrzebują zgodnego `raylib.dll` dostępnego dla procesu.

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
