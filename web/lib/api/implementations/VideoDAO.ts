import type { IVideoDAO } from "../interfaces/IVideoDAO";
import type { VideosResponse } from "../types";
import { BaseDAO } from "./BaseDAO";

export class VideoDAO extends BaseDAO implements IVideoDAO {
  // Les chaînes publient au plus quelques vidéos par heure.
  latest(hours = 48, limit = 24) {
    return this.read<VideosResponse>("/videos", { params: { hours, limit }, revalidate: 300 });
  }
}
