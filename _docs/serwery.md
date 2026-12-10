# koncept desaignu serwerów
chciałbym aby serwery były ultra łatwe do zahostowania i mam taki pomysł:
niech serwer gry będzie serwerem HTTP gdzie komunikacja odbywa się przez WebSockety


# arhistektura:
* jest to koncept który narazie nie będzie odzwierciedlał stanu rzeczywistego

serwer `Region Shard` będzie zwracał graczowi informacje do jakiego serwera ma się połączyć an czas bycia online w grze

`Region Manager` - serwr który trackuje konta graczy, zasoby, robi sync, listy znajomych, wiadomości

serwer `Game Server` na nim będą odbywały się rozgrywki
 