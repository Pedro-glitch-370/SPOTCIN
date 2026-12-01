import { useState } from "react";
import { api, setToken } from "../services/api";
import { ApiError } from "../types/song";
import logo from "../assets/Cin.png";

interface Props {
  onAuth: () => void;
}

export function AuthForm({ onAuth }: Props) {
  const [mode, setMode] = useState<"login" | "register">("login");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setLoading(true);
    try {
      if (mode === "register") {
        await api.register(email, password);
        // depois que registra, faz o login automaticamente
      }
      const { token } = await api.login(email, password);
      setToken(token);
      onAuth();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Erro inesperado.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="auth-wrapper">
      <form className="auth-card" onSubmit={submit}>

        <div className="tittle">
          <img src={logo} alt="Logo do Cin" className="logo-card"/>
          <h1>{mode === "login" ? "Entrar" : "Criar conta"}</h1>
        </div>

        <label>
          <input
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
            autoFocus
            placeholder="E-mail"
          />
        </label>

        <label>
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
            minLength={6}
            placeholder="Senha"
          />
        </label>

        {error && <div className="error">{error}</div>}

        <button
          type="button"
          className="link"
          onClick={() => {
            setMode(mode === "login" ? "register" : "login");
            setError(null);
          }}
        >
          {mode === "login" ? "Não tem conta? Cadastre-se" : "Já tem conta? Entrar"}
        </button>

        <button type="submit" disabled={loading}>
              {loading ? "…" : mode === "login" ? "Entrar" : "Cadastrar"}
        </button>




      </form>
      <div className="auth-welcome">
        <h2>Bem vindo ao <span style={{color : '#e03939'}}>SpotCIN</span></h2>
        <p>
          Descubra novos artistas, crie suas playlists e aumente o som onde estiver.
        </p>
      </div>
      
    </div>
  );
}