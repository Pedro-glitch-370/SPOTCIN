import Logo from '/src/assets/Home.png';

interface Props {
  onLogout: () => void;
  query: string;
  onQueryChange: (q: string) => void;
}

export function Navbar({ onLogout, query, onQueryChange }: Props) {

  return (
    <nav> 
       <a href="#Home" className='Home'><img src={Logo} alt="Logo do cin" className='LogoNav' /></a>
       <input
         type="search"
         placeholder='O que vamos ouvir?'
         aria-label="Buscar no catálogo"
         value={query}
         onChange={(e) => onQueryChange(e.target.value)}
         onKeyDown={(e) => e.key === "Escape" && onQueryChange("")}
       />
          <div className="nav_bar">
            <button className="logout-btn" onClick={onLogout}>
              Sair
            </button>
          </div>
      </nav>
  )
}
