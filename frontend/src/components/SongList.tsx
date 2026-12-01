import { useEffect, useState } from "react";
import { api } from "../services/api";
import { fmt } from "../utils/format";
import { ApiError, type Song } from "../types/song";

interface Props {
  selectedId: string | null;
  onSelect: (song: Song) => void;
  onLoaded?: (songs: Song[]) => void;
  query?: string;
}

// minúsculas e sem acentos, para a busca ignorar os dois
function normalize(text: string): string {
  return text.normalize("NFD").replace(/[\u0300-\u036f]/g, "").toLowerCase().trim();
}

export function SongList({ selectedId, onSelect, onLoaded, query = "" }: Props) {
  const [songs, setSongs] = useState<Song[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    api
      .listSongs()
      .then((s) => {
        if (!cancelled) {
          setSongs(s);
          onLoaded?.(s);
        }
      })
      .catch((e) => {
        if (!cancelled) {
          setError(
            e instanceof ApiError ? e.message : "Erro ao carregar catálogo.",
          );
        }
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
    };
  }, [onLoaded]);

  if (loading) return <p className="muted">Carregando catálogo…</p>;
  if (error) return <p className="error">Catálogo: {error}</p>;
  if (songs.length === 0) return <p className="muted">Catálogo vazio.</p>;

  const q = normalize(query);
  const visible = q ? songs.filter((s) => normalize(s.title).includes(q)) : songs;
  if (visible.length === 0) {
    return <p className="muted">Nenhuma faixa encontrada para “{query.trim()}”.</p>;
  }

  return (
    <div className="song-grid">
      {visible.map((s) => (
        <div
          key={s.id}
          className={`song-card ${s.id === selectedId ? "selected" : ""}`}
          onClick={() => onSelect(s)}
        >
          <img className="song-cover" src={api.coverUrl(s)} alt="" loading="lazy" />
          <div className="song-title">{s.title}</div>
          <div className="song-meta">
            {fmt(s.duration)}
          </div>
        </div>
      ))}
    </div>
  );
}