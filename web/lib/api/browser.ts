import { APIClient } from "./implementations/APIClient";
import { createReadApi } from "./readApi";

export const PROXY_PATH = "/api";

export const browserApi = createReadApi(new APIClient(PROXY_PATH));
