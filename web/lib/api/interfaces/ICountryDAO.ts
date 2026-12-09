import type { ApiResult, CountriesResponse } from "../types";

export interface ICountryDAO {
  covered(hours?: number): Promise<ApiResult<CountriesResponse>>;
}
