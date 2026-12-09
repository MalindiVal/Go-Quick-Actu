// Recherche d'un sujet : mène à sa synthèse multi-sources.
export function SearchForm() {
  return (
    <form action="/synthese" role="search" className="search">
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="#6B665C" strokeWidth="2" aria-hidden="true">
        <circle cx="11" cy="11" r="7" />
        <path d="M20 20l-4-4" />
      </svg>
      <label htmlFor="q" className="sr-only">
        Synthétiser un sujet
      </label>
      <input id="q" name="keyword" type="search" placeholder="Synthétiser un sujet (ex. budget)" required />
    </form>
  );
}
