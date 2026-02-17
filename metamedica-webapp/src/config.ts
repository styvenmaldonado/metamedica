// src/config.ts

/**
 * This file centralizes access to environment variables, making it easier
 * to manage and type-check application-wide configuration.
 *
 * Vite exposes environment variables on the `import.meta.env` object.
 * Only variables prefixed with `VITE_` are exposed to the client-side code.
 */
const config = {
  /**
   * The URI to redirect to after successful authentication from the auth server.
   * This is where the authorization server will send the user back with an auth code.
   * @example 'http://localhost:5173/callback'
   */
  redirectUri: import.meta.env.VITE_REDIRECT_URI as string,

  /**
   * The application's unique client ID, issued by the authorization server
   * when the application was registered.
   * @example 'my-awesome-client-id'
   */
  clientId: import.meta.env.VITE_CLIENT_ID as string,
};

// A simple validation to ensure that the environment variables are set.
// This will throw an error during application startup if a variable is missing.
if (!config.redirectUri || !config.clientId) {
  throw new Error(
    'Missing required environment variables: VITE_REDIRECT_URI or VITE_CLIENT_ID. Please check your .env file.'
  );
}

export default config;
