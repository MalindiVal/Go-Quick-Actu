import type { IAPIClient } from "./interfaces/IAPIClient";
import { CountryDAO } from "./implementations/CountryDAO";
import { DigestDAO } from "./implementations/DigestDAO";
import { FactCheckDAO } from "./implementations/FactCheckDAO";
import { SourceDAO } from "./implementations/SourceDAO";
import { SynthesisDAO } from "./implementations/SynthesisDAO";
import { TrendingDAO } from "./implementations/TrendingDAO";
import { VideoDAO } from "./implementations/VideoDAO";
import { VoteDAO } from "./implementations/VoteDAO";

export function createReadApi(client: IAPIClient) {
  return {
    digests: new DigestDAO(client),
    syntheses: new SynthesisDAO(client),
    sources: new SourceDAO(client),
    trending: new TrendingDAO(client),
    videos: new VideoDAO(client),
    factchecks: new FactCheckDAO(client),
    countries: new CountryDAO(client),
    votes: new VoteDAO(client),
  };
}

export type ReadApi = ReturnType<typeof createReadApi>;
