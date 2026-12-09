import Link from "next/link";
import type { DigestStory } from "@/lib/api";
import { countKinds, kindsText, synthesisHref } from "@/lib/format";
import { CoverageBar, SourceName } from "./ui";
import { ArticleImage } from "./ArticleImage";
import { Ratings } from "./Ratings";

// Affiche les événements d'un résumé : la place de chacun dépend de son
// niveau d'importance (5 : carte pleine largeur, 4 : 2 colonnes,
// 3 : colonnes légères, 1–2 : liste « En bref »).
export function Stories({ stories }: { stories: DigestStory[] }) {
  const hero = stories.filter((s) => s.importance.level >= 5);
  const major = stories.filter((s) => s.importance.level === 4);
  const notable = stories.filter((s) => s.importance.level === 3);
  const brief = stories.filter((s) => s.importance.level <= 2);

  return (
    <>
      {hero.map((s) => (
        <Hero key={s.title} story={s} />
      ))}
      {major.length > 0 && (
        <div className="grid-major">
          {major.map((s) => (
            <Major key={s.title} story={s} />
          ))}
        </div>
      )}
      {notable.length > 0 && (
        <div className="grid-notable">
          {notable.map((s) => (
            <Notable key={s.title} story={s} />
          ))}
        </div>
      )}
      {brief.length > 0 && (
        <section aria-labelledby="bref" className="briefs card">
          <h2 id="bref" className="section-title" style={{ marginBottom: 8 }}>
            En bref
          </h2>
          {brief.map((s) => (
            <BriefRow key={s.title} story={s} />
          ))}
        </section>
      )}
    </>
  );
}

const topicsText = (s: DigestStory) => s.topics.join(" · ");

// Média dont vient l'image de l'événement, pour la créditer.
const imageCredit = (s: DigestStory) => s.articles.find((a) => a.image === s.image)?.source;

function SynthesisLink({ story, children, className = "link-arrow" }: { story: DigestStory; children: React.ReactNode; className?: string }) {
  if (!story.keyword) return null;
  return (
    <Link href={synthesisHref(story.keyword)} className={className}>
      {children}
    </Link>
  );
}

// Liste dépliable des contenus sur lesquels l'événement s'appuie.
function Articles({ story }: { story: DigestStory }) {
  if (story.articles.length === 0) return null;
  return (
    <details className="story-articles">
      <summary>
        {story.articles.length} contenu{story.articles.length > 1 ? "s" : ""}
      </summary>
      <ul>
        {story.articles.map((a) => (
          <li key={a.link}>
            <span>
              <SourceName name={a.source} size={14} /> ·{" "}
            </span>
            <a href={a.link} target="_blank" rel="noreferrer">
              {a.title}
            </a>
          </li>
        ))}
      </ul>
    </details>
  );
}

function Hero({ story }: { story: DigestStory }) {
  const counts = countKinds(story.sources);
  const { importance: imp } = story;
  return (
    <article className="card story-hero">
      <ArticleImage src={story.image} credit={imageCredit(story)} className="story-hero__img" />
      <div className="story-hero__main">
        <div className="story-meta">
          <span className="badge badge--solid">
            {imp.label} · {imp.score}
          </span>
          <span className="eyebrow">{topicsText(story)}</span>
        </div>
        <h2>{story.title}</h2>
        <Ratings work={story.work} />
        <p>{story.summary}</p>
        <div className="story-foot">
          <SynthesisLink story={story} className="btn">
            Comparer les {story.sources.length} sources →
          </SynthesisLink>
          <Articles story={story} />
        </div>
      </div>
      <div className="story-hero__side">
        <div style={{ fontSize: 13, fontWeight: 600 }}>Qui en parle</div>
        <CoverageBar counts={counts} />
        <div className="subtle">{kindsText(counts)}</div>
        <div className="source-names">
          {story.sources.map((s) => (
            <SourceName key={s.name} name={s.name} size={14} />
          ))}
        </div>
      </div>
    </article>
  );
}

function Major({ story }: { story: DigestStory }) {
  const { importance: imp } = story;
  return (
    <article className="card story-major">
      <ArticleImage src={story.image} credit={imageCredit(story)} className="story-major__img" />
      <div className="story-meta">
        <span className="badge badge--outline">
          {imp.label} · {imp.score}
        </span>
        <span className="eyebrow">{topicsText(story)}</span>
      </div>
      <h3>{story.title}</h3>
      <Ratings work={story.work} />
      <p>{story.summary}</p>
      <div className="story-foot">
        <CoverageBar counts={countKinds(story.sources)} thin />
        <span className="subtle" style={{ flex: 1 }}>
          {story.sources.length} sources
        </span>
        <SynthesisLink story={story}>Synthèse →</SynthesisLink>
      </div>
      <Articles story={story} />
    </article>
  );
}

function Notable({ story }: { story: DigestStory }) {
  return (
    <article className="story-notable">
      <ArticleImage src={story.image} className="story-notable__img" />
      <div className="eyebrow" style={{ fontSize: 11 }}>
        {story.importance.label} · {topicsText(story)}
      </div>
      <h3>{story.title}</h3>
      <Ratings work={story.work} compact />
      <p>{story.summary}</p>
      <div className="story-foot">
        <span className="subtle">{story.sources.length} sources</span>
        <SynthesisLink story={story}>Synthèse →</SynthesisLink>
      </div>
      <Articles story={story} />
    </article>
  );
}

function BriefRow({ story }: { story: DigestStory }) {
  const first = story.articles[0];
  const content = (
    <>
      <ArticleImage src={story.image} className="brief__img" />
      <span className="eyebrow">{topicsText(story)}</span>
      <strong>{story.title}</strong>
      <span className="subtle" style={{ fontSize: 12 }}>
        {story.importance.label} · {story.sources.length} source{story.sources.length > 1 ? "s" : ""}
      </span>
    </>
  );
  if (story.keyword)
    return (
      <Link href={synthesisHref(story.keyword)} className="brief">
        {content}
      </Link>
    );
  if (first)
    return (
      <a href={first.link} target="_blank" rel="noreferrer" className="brief">
        {content}
      </a>
    );
  return <div className="brief">{content}</div>;
}
