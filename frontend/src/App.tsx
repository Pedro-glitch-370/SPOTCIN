import HoraAtual from './components/Hora';
import { Navbar } from './components/Navbar';
import Cin from '../src/assets/Cin.png';
import { useCallback, useEffect, useState } from 'react';
import { clearToken, getToken } from "./services/api";
import { HealthIndicator } from './components/HealthIndicator';
import { SongList } from './components/SongList';
import { Player } from './components/Player';
import { ErrorToast } from './components/ErrorToast';
import { AuthForm } from './components/AuthForm';
import type { Song } from './types/song';

export function App() {
  const [authed, setAuthed] = useState<boolean>(!!getToken());
  const [selected, setSelected] = useState<Song | null>(null);
  const [toast, setToast] = useState<string | null>(null);
  const [songs, setSongs] = useState<Song[]>([]);
  const [query, setQuery] = useState("");
  // aberta pelas setas com a anterior tocando
  const [autoPlay, setAutoPlay] = useState(false);
  const handleLoaded = useCallback((s: Song[]) => setSongs(s), []);

  // qualquer 401 em qualquer chamada ativa o logout
  useEffect(() => {
    const onUnauthorized = () => {
      setAuthed(false);
      setSelected(null); // fecha o player
      setToast("Sessão expirada. Faça login novamente.");
    };
    window.addEventListener("spotcin:unauthorized", onUnauthorized);
    return () => window.removeEventListener("spotcin:unauthorized", onUnauthorized);
  }, []);

  if (!authed) {
    return <AuthForm onAuth={() => setAuthed(true)} />;
  }

  const idx = selected ? songs.findIndex((s) => s.id === selected.id) : -1;
  const prevSong = idx > 0 ? songs[idx - 1] : null;
  const nextSong = idx >= 0 && idx < songs.length - 1 ? songs[idx + 1] : null;

  function selectFromCatalog(song: Song) {
    setAutoPlay(false);
    setSelected(song);
  }

  function goTo(song: Song | null, wasPlaying: boolean) {
    if (!song) return;
    setAutoPlay(wasPlaying);
    setSelected(song);
  }

  function handleLogout() {
    clearToken();
    setQuery("");
    setAuthed(false);
    setSelected(null);
  }

  return (
    <div className="app">
      <Navbar onLogout={handleLogout} query={query} onQueryChange={setQuery} />
      
      <article className="painel">

        <main className="main-area">
          <header className="top-bar">
            <section className="logo-message">
              <img src={Cin} alt="Logo do cin" className='logo' />
              <HoraAtual />
            </section>
          </header>

          <section className="catalog-section">
            <h2>Catálogo</h2>
            <SongList
              selectedId={selected?.id ?? null}
              onSelect={selectFromCatalog}
              onLoaded={handleLoaded}
              query={query}
            />
          </section>
        </main>

        <aside className="sidebar">
          <HealthIndicator />
          <section className="player-section">
            <Player
              key={selected?.id}
              song={selected}
              onClose={() => setSelected(null)}
              autoPlay={autoPlay}
              onPrev={prevSong ? (playing) => goTo(prevSong, playing) : undefined}
              onNext={nextSong ? (playing) => goTo(nextSong, playing) : undefined}
            />
          </section>
        </aside>
      </article>

      <ErrorToast message={toast} onClose={() => setToast(null)} />
    </div>
  );
}
