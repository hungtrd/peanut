// Each binary serves only its own spec. The server replaces __SPEC_URL__
// with it when it serves this file (/openapi/client.yaml on the client
// listener, /openapi/admin.yaml on the admin one).
window.onload = function () {
  window.ui = SwaggerUIBundle({
    url: "__SPEC_URL__",
    dom_id: "#swagger-ui",
    deepLinking: true,
    validatorUrl: null,
    docExpansion: "list",
    // Same-origin requests send the session cookie, so "Try it out" works
    // after a login; the admin token goes in through "Authorize".
    withCredentials: true,
    presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],
    plugins: [SwaggerUIBundle.plugins.DownloadUrl],
    layout: "StandaloneLayout",
  });
};
