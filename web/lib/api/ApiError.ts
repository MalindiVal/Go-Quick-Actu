// Erreur d'un appel à l'API. status vaut 0 quand l'API ne répond pas.
export class ApiError extends Error {
  constructor(
    public readonly status: number,
    message: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
}
