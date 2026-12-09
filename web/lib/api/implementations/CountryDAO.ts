import type { ICountryDAO } from "../interfaces/ICountryDAO";
import type { CountriesResponse } from "../types";
import { BaseDAO } from "./BaseDAO";

export class CountryDAO extends BaseDAO implements ICountryDAO {
  // Pays dont parlent les contenus de la période, les plus couverts d'abord.
  covered(hours = 168) {
    return this.read<CountriesResponse>("/countries", { params: { hours }, revalidate: 300 });
  }
}
