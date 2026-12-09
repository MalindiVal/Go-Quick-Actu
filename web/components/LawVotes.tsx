import type { GroupPosition, GroupVote, Law, ParliamentVote } from "@/lib/api/types";
import { formatDate } from "@/lib/format";

const CHAMBER: Record<ParliamentVote["chamber"], string> = {
  assemblee: "Assemblée nationale",
  senat: "Sénat",
};

const POSITION: Record<GroupPosition, string> = {
  pour: "Pour",
  contre: "Contre",
  abstention: "Abstention",
  partagé: "Partagé",
};

// Un texte de loi et les votes de chaque chambre sur son ensemble, avec la
// position de chaque groupe politique.
export function LawVotes({ law, headingLevel = 3 }: { law: Law; headingLevel?: 2 | 3 }) {
  const Heading = headingLevel === 2 ? "h2" : "h3";
  return (
    <article className="card law">
      <Heading className="law__title">{law.title}</Heading>
      {law.votes.map((v) => (
        <ChamberVote key={v.chamber + v.number} vote={v} />
      ))}
    </article>
  );
}

function ChamberVote({ vote: v }: { vote: ParliamentVote }) {
  return (
    <section className="law__vote" aria-label={`${CHAMBER[v.chamber]}, ${formatDate(v.date)}`}>
      <div className="law__head">
        <strong>{CHAMBER[v.chamber]}</strong>
        <span className="subtle">
          {formatDate(v.date)}
          {v.stage && <> · {v.stage}</>}
        </span>
        <span className={"badge " + (v.adopted ? "badge--adopted" : "badge--rejected")}>{v.adopted ? "Adopté" : "Rejeté"}</span>
        <a href={v.url} target="_blank" rel="noreferrer" className="subtle law__link">
          Scrutin n° {v.number}
        </a>
      </div>
      <p className="subtle">
        {v.pour} pour · {v.contre} contre · {v.abstention} abstention{v.abstention > 1 ? "s" : ""}
        {v.non_votants > 0 && <> · {v.non_votants} n&apos;ont pas pris part au vote</>}
      </p>
      <ul className="groups">
        {v.groups.map((g) => (
          <GroupRow key={g.name} group={g} />
        ))}
      </ul>
    </section>
  );
}

// Une barre par groupe : la part de ses membres qui a voté pour, contre ou
// s'est abstenue. Le reste n'a pas voté (absents, délégations non utilisées).
function GroupRow({ group: g }: { group: GroupVote }) {
  const total = Math.max(g.members, g.pour + g.contre + g.abstention + g.non_votants, 1);
  const pct = (n: number) => (100 * n) / total + "%";
  const voted = g.pour + g.contre + g.abstention;
  const detail = `${g.pour} pour, ${g.contre} contre, ${g.abstention} abstention${g.abstention > 1 ? "s" : ""}, sur ${g.members} membres`;
  return (
    <li className="group-row">
      <span className="group-row__name" title={g.name}>
        {g.short || g.name}
      </span>
      <span className="group-row__bar" role="img" aria-label={`${g.name} : ${detail}`} title={detail}>
        <span className="vote-for" style={{ width: pct(g.pour) }} />
        <span className="vote-against" style={{ width: pct(g.contre) }} />
        <span className="vote-abstain" style={{ width: pct(g.abstention) }} />
      </span>
      <span className={"group-row__pos pos--" + (voted ? g.position : "none")}>{voted ? POSITION[g.position] : "N'a pas voté"}</span>
    </li>
  );
}

// Légende des couleurs des barres de vote.
export function VoteLegend() {
  return (
    <p className="vote-legend subtle">
      <span>
        <i className="vote-for" /> Pour
      </span>
      <span>
        <i className="vote-against" /> Contre
      </span>
      <span>
        <i className="vote-abstain" /> Abstention
      </span>
      <span>
        <i className="vote-absent" /> N&apos;a pas voté
      </span>
    </p>
  );
}
