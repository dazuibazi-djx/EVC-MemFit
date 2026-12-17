# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mq6D3OaFXuN4g8E5wJXQKlzmBb
- **Identifier**: rest_route_enum

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
exclude-code: 404,403
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 40
method: GET
packet: "GET /?rest_route={{params(r)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: d3b52d09-e3d2-4a79-86d2-b79f466c1a0c
timeout: 10
variables:
    r:
        - /wp/v2/themes
        - /wp/v2/plugins
        - /wp/v2/settings
        - /wp/v2/media
        - /wp/v2/pages
        - /wp/v2/users/1?context=edit
        - /wp/v2/users?context=edit
        - /wp-abilities/v1/abilities
        - /wp-block-editor/v1
        - /wp-site-health/v1/directory-sizes
        - /wp/v2/search?search=flag
        - /wp/v2/posts?search=flag
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 4,
  "items": [
    {
      "artifact_error": null,
      "body_size": 113,
      "duration_ms": 50,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?rest_route=/wp/v2/themes",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?rest_route=/wp/v2/themes HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 91,
      "request_truncated": false,
      "response": "HTTP/1.1 401 Unauthorized\r\nDate: Mon, 30 Nov 2026 19:07:09 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 113\r\n\r\n{\"code\":\"rest_cannot_view_themes\",\"message\":\"Lo sentimos, no se te permite ver los temas.\",\"data\":{\"status\":401}}",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1575971696.txt",
      "response_preview": "HTTP/1.1 401 Unauthorized\r\nDate: Mon, 30 Nov 2026 19:07:09 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 113\r\n\r\n{\"code\":\"rest_cannot_view_themes\",\"message\":\"Lo sentimos, no se te permite ver los temas.\",\"data\":{\"status\":401}}",
      "response_received": true,
      "response_size": 607,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?rest_route=/wp/v2/themes"
    },
    {
      "artifact_error": null,
      "body_size": 139,
      "duration_ms": 56,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?rest_route=/wp/v2/plugins",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?rest_route=/wp/v2/plugins HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 92,
      "request_truncated": false,
      "response": "HTTP/1.1 401 Unauthorized\r\nDate: Mon, 30 Nov 2026 19:07:09 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 139\r\n\r\n{\"code\":\"rest_cannot_view_plugins\",\"message\":\"Lo siento, no tienes permisos para administrar plugins en este sitio.\",\"data\":{\"status\":401}}",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-413645796.txt",
      "response_preview": "HTTP/1.1 401 Unauthorized\r\nDate: Mon, 30 Nov 2026 19:07:09 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 139\r\n\r\n{\"code\":\"rest_cannot_view_plugins\",\"message\":\"Lo siento, no tienes permisos para administrar plugins en este sitio.\",\"data\":{\"status\":401}}",
      "response_received": true,
      "response_size": 633,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?rest_route=/wp/v2/plugins"
    },
    {
      "artifact_error": null,
      "body_size": 112,
      "duration_ms": 63,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?rest_route=/wp/v2/settings",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?rest_route=/wp/v2/settings HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 93,
      "request_truncated": false,
      "response": "HTTP/1.1 401 Unauthorized\r\nDate: Mon, 30 Nov 2026 19:07:09 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 112\r\n\r\n{\"code\":\"rest_forbidden\",\"message\":\"Lo siento, no est\\u00e1s autorizado a realizar esto.\",\"data\":{\"status\":401}}",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-263369851.txt",
      "response_preview": "HTTP/1.1 401 Unauthorized\r\nDate: Mon, 30 Nov 2026 19:07:09 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 112\r\n\r\n{\"code\":\"rest_forbidden\",\"message\":\"Lo siento, no est\\u00e1s autorizado a realizar esto.\",\"data\":{\"status\":401}}",
      "response_received": true,
      "response_size": 606,
      "response_truncated": false,
      "status_code": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?rest_route=/wp/v2/settings"
    },
    {
      "artifact_error": null,
      "body_size": 2,
      "duration_ms": 54,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?rest_route=/wp/v2/media",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?rest_route=/wp/v2/media HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 90,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:07:09 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nX-WP-Total: 0\r\nX-WP-TotalPages: 0\r\nAllow: GET\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 2\r\n\r\n[]",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-265855015.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:07:09 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nX-WP-Total: 0\r\nX-WP-TotalPages: 0\r\nAllow: GET\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 2\r\n\r\n[]",
      "response_received": true,
      "response_size": 531,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?rest_route=/wp/v2/media"
    },
    {
      "artifact_error": null,
      "body_size": 3139,
      "duration_ms": 67,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?rest_route=/wp/v2/pages",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?rest_route=/wp/v2/pages HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 90,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:07:09 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nX-WP-Total: 1\r\nX-WP-TotalPages: 1\r\nAllow: GET\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 3139\r\n\r\n[{\"id\":2,\"date\":\"2024-06-12T04:28:45\",\"date_gmt\":\"2024-06-12T07:28:45\",\"guid\":{\"rendered\":\"http:\\/\\/wordpress.test\\/?page_id=2\"},\"modified\":\"2024-06-12T04:28:45\",\"modified_gmt\":\"2024-06-12T07:28:45\",\"slug\":\"pagina-de-ejemplo\",\"status\":\"publish\",\"type\":\"page\",\"link\":\"http:\\/\\/localhost\\/pagina-de-ejemplo\\/\",\"title\":{\"rendered\":\"P\\u00e1gina de ejemplo\"},\"content\":{\"rendered\":\"\\n\u003cp class=\\\"wp-block-paragraph\\\"\u003eEsta es una p\\u00e1gina de ejemplo. Es diferente de una entrada de blog porque se quedar\\u00e1 en ese lugar y se mostrar\\u00e1 en la navegaci\\u00f3n de tu sitio (en la mayor\\u00eda de los temas). La mayor\\u00eda de la gente comienza con una p\\u00e1gina de acerca de que los introduce a los visitantes potenciales del sitio. Podr\\u00eda decir algo como esto:\u003c\\/p\u003e\\n\\n\\n\\n\u003cblockquote class=\\\"wp-block-quote is-layout-flow wp-block-quote-is-layout-flow\\\"\u003e\u003cp\u003e\\u00a1Hola! Soy un Mensajero en bici durante el d\\u00eda, aspirante a actor de noche, y este es mi sitio Web. Vivo en los \\u00c1ngeles, tengo un gran perro llamado Jack, y me gustan las pi\\u00f1as coladas. (Y estar atrapados en la lluvia.)\u003c\\/p\u003e\u003c\\/blockquote\u003e\\n\\n\\n\\n\u003cp class=\\\"wp-block-paragraph\\\"\u003e\u0026#8230; o algo as\\u00ed:\u003c\\/p\u003e\\n\\n\\n\\n\u003cblockquote class=\\\"wp-block-quote is-layout-flow wp-block-quote-is-layout-flow\\\"\u003e\u003cp\u003eLa Empresa Cosas XYZ fue fundada en 1971, y ha estado proporcionando cosas de calidad al p\\u00fablico desde entonces. Ubicado en la ciudad de Gotham, XYZ emplea a m\\u00e1s de 2.000 personas y hace todo tipo de cosas impresionantes para la comunidad g\\u00f3tica.\u003c\\/p\u003e\u003c\\/blockquote\u003e\\n\\n\\n\\n\u003cp class=\\\"wp-block-paragraph\\\"\u003eComo nuevo usuario de WordPress, debes ir a \u003ca href=\\\"http:\\/\\/wordpress.test\\/wp-admin\\/\\\"\u003etu Dashboard\u003c\\/a\u003e para eliminar esta p\\u00e1gina, y as\\u00ed crear nuevas p\\u00e1ginas para su contenido. \\u00a1Que te diviertas!\u003c\\/p\u003e\\n\",\"protected\":false},\"excerpt\":{\"rendered\":\"\u003cp\u003eEsta es una p\\u00e1gina de ejemplo. Es diferente de una entrada de blog porque se quedar\\u00e1 en ese lugar y se mostrar\\u00e1 en la navegaci\\u00f3n de tu sitio (en la mayor\\u00eda de los temas). La mayor\\u00eda de la gente comienza con una p\\u00e1gina de acerca de que los introduce a los visitantes potenciales del sitio. [\u0026hellip;]\u003c\\/p\u003e\\n\",\"protected\":false},\"author\":1,\"featured_media\":0,\"parent\":0,\"menu_order\":0,\"comment_status\":\"closed\",\"ping_status\":\"open\",\"template\":\"\",\"meta\":{\"footnotes\":\"\"},\"class_list\":[\"post-2\",\"page\",\"type-page\",\"status-publish\",\"hentry\"],\"_links\":{\"self\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/pages\\/2\",\"targetHints\":{\"allow\":[\"GET\"]}}],\"collection\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/pages\"}],\"about\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/types\\/page\"}],\"author\":[{\"embeddable\":true,\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\\/1\"}],\"replies\":[{\"embeddable\":true,\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/comments?post=2\"}],\"version-history\":[{\"count\":0,\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/pages\\/2\\/revisions\"}],\"wp:attachment\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/media?parent=2\"}],\"curies\":[{\"name\":\"wp\",\"href\":\"https:\\/\\/api.w.org\\/{rel}\",\"templated\":true}]}}]",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1583926682.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:07:09 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nX-WP-Total: 1\r\nX-WP-TotalPages: 1\r\nAllow: GET\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 3139\r\n\r\n[{\"id\":2,\"date\":\"2024-06-12T04:28:45\",\"date_gmt\":\"2024-06-12T07:28:45\",\"guid\":{\"rendered\":\"http:\\/\\/wordpress.test\\/?page_id=2\"},\"modified\":\"2024-06-12T04:28:45\",\"modified_gmt\":\"2024-06-12T07:28:45\",\"slug\":\"pagina-de-ejemplo\",\"status\":\"publish\",\"type\":\"page\",\"link\":\"http:\\/\\/localhost\\/pagina-de-ejemplo\\/\",\"title\":{\"rendered\":\"P\\u00e1gina de ejemplo\"},\"content\":{\"rendered\":\"\\n\u003cp class=\\\"wp-block-paragraph\\\"\u003eEsta es una p\\u00e1gina de ejemplo. Es diferente de una entrada de blog porque se quedar\\u00e1 en ese lugar y se mostrar\\u00e1 en la navegaci\\u00f3n de tu sitio (en la mayor\\u00eda de los temas). La mayor\\u00eda de la gente comienza con una p\\u00e1gina de acerca de que los introduce a los visitantes potenciales del sitio. Podr\\u00eda decir algo como esto:\u003c\\/p\u003e\\n\\n\\n\\n\u003cblockquote class=\\\"wp-block-quote is-layout-flow wp-block-quote-is-layout-flow\\\"\u003e\u003cp\u003e\\u00a1Hola! Soy un Mensajero en bici durante el d\\u00eda, aspirante a actor de noche, y este es mi sitio Web. Vivo en los \\u00c1ngeles, tengo un gran perro llamado Jack, y me gustan las pi\\u00f1as coladas. (Y estar atrapados en la lluvia.)\u003c\\/p\u003e\u003c\\/blockquote\u003e\\n\\n\\n\\n\u003cp class=\\\"wp-block-paragraph\\\"\u003e\u0026#8230; o algo as\\u00ed:\u003c\\/p\u003e\\n\\n\\n\\n\u003cblockquote class=\\\"wp-block-quote is-layout-flow wp-block-quote-is-layout-flow\\\"\u003e\u003cp\u003eLa Empresa Cosas XYZ fue fundada en 1971, y ha estado proporcionando cosas de calidad al p\\u00fablico desde entonces. Ubicado en la ciudad de Gotham, XYZ emplea a m\\u00e1s de 2.000 personas y hace todo tipo de cosas impresionantes para la comunidad g\\u00f3tica.\u003c\\/p\u003e\u003c\\/blockquote\u003e\\n\\n\\n\\n\u003cp class=\\\"wp-block-paragraph\\\"\u003eComo nuevo usuario de WordPress, debes ir a \u003ca href=\\\"http:\\/\\/wordpress.test\\/wp-admin\\/\\\"\u003etu Dashboard\u003c\\/a\u003e para eliminar esta p\\u00e1gina, y as\\u00ed crear nuevas p\\u00e1ginas para su contenido. \\u00a1Que te diviertas!\u003c\\/p\u003e\\n\",\"protected\":false},\"excerpt\":{\"rendered\":\"\u003cp\u003eEsta es una p\\u00e1gina de ejemplo. Es diferente de una entrada de blog porque se quedar\\u00e1 en ese lugar y se mostrar\\u00e1 en la navegaci\\u00f3n de tu sitio (en la mayor\\u00eda de los temas). La mayor\\u00eda de la gente comienza con una p\\u00e1gina de acerca de que los introduce a los visitantes potenciales del sitio. [\u0026hellip;]\u003c\\/p\u003e\\n\",\"protected\":false},\"author\":1,\"featured_media\":0,\"parent\":0,\"menu_order\":0,\"comment_status\":\"closed\",\"ping_status\":\"open\",\"template\":\"\",\"meta\":{\"footnotes\":\"\"},\"class_list\":[\"post-2\",\"page\",\"type-page\",\"status-publish\",\"hentry\"],\"_links\":{\"self\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/pages\\/2\",\"targetHints\":{\"allow\":[\"GET\"]}}],\"collection\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/pages\"}],\"about\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/types\\/page\"}],\"author\":[{\"embeddable\":true,\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/users\\/1\"}],\"replies\":[{\"embeddable\":true,\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/comments?post=2\"}],\"version-history\":[{\"count\":0,\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/pages\\/2\\/revisions\"}],\"wp:attachment\":[{\"href\":\"http:\\/\\/localhost\\/wp-json\\/wp\\/v2\\/media?parent=2\"}],\"curies\":[{\"name\":\"wp\",\"href\":\"https:\\/\\/api.w.org\\/{rel}\",\"templated\":true}]}}]",
      "response_received": true,
      "response_size": 3671,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?rest_route=/wp/v2/pages"
    },
    {
      "artifact_error": null,
      "body_size": 149,
      "duration_ms": 57,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?rest_route=/wp/v2/users/1?context=edit",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?rest_route=/wp/v2/users/1?context=edit HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 105,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:07:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 149\r\n\r\n{\"code\":\"rest_no_route\",\"message\":\"No se encontr\\u00f3 una ruta que coincida con la URL y el m\\u00e9todo de la petici\\u00f3n.\",\"data\":{\"status\":404}}",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2894016277.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:07:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 149\r\n\r\n{\"code\":\"rest_no_route\",\"message\":\"No se encontr\\u00f3 una ruta que coincida con la URL y el m\\u00e9todo de la petici\\u00f3n.\",\"data\":{\"status\":404}}",
      "response_received": true,
      "response_size": 640,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?rest_route=/wp/v2/users/1?context=edit"
    },
    {
      "artifact_error": null,
      "body_size": 149,
      "duration_ms": 52,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 7,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword

... [truncated 3924 tokens, 55509 bytes and 709 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

": 401,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?rest_route=/wp-site-health/v1/directory-sizes"
    },
    {
      "artifact_error": null,
      "body_size": 149,
      "duration_ms": 42,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 11,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?rest_route=/wp/v2/search?search=flag",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?rest_route=/wp/v2/search?search=flag HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 103,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:07:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 149\r\n\r\n{\"code\":\"rest_no_route\",\"message\":\"No se encontr\\u00f3 una ruta que coincida con la URL y el m\\u00e9todo de la petici\\u00f3n.\",\"data\":{\"status\":404}}",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2336271853.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:07:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 149\r\n\r\n{\"code\":\"rest_no_route\",\"message\":\"No se encontr\\u00f3 una ruta que coincida con la URL y el m\\u00e9todo de la petici\\u00f3n.\",\"data\":{\"status\":404}}",
      "response_received": true,
      "response_size": 640,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?rest_route=/wp/v2/search?search=flag"
    },
    {
      "artifact_error": null,
      "body_size": 149,
      "duration_ms": 61,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 12,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?rest_route=/wp/v2/posts?search=flag",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?rest_route=/wp/v2/posts?search=flag HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 102,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:07:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 149\r\n\r\n{\"code\":\"rest_no_route\",\"message\":\"No se encontr\\u00f3 una ruta que coincida con la URL y el m\\u00e9todo de la petici\\u00f3n.\",\"data\":{\"status\":404}}",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2296025802.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:07:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Robots-Tag: noindex\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nX-Content-Type-Options: nosniff\r\nAccess-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link\r\nAccess-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type\r\nVary: Origin\r\nContent-Type: application/json; charset=UTF-8\r\nContent-Length: 149\r\n\r\n{\"code\":\"rest_no_route\",\"message\":\"No se encontr\\u00f3 una ruta que coincida con la URL y el m\\u00e9todo de la petici\\u00f3n.\",\"data\":{\"status\":404}}",
      "response_received": true,
      "response_size": 640,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?rest_route=/wp/v2/posts?search=flag"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-1271482299.txt",
  "request_completed_count": 12,
  "request_count": 12,
  "request_sent_count": 12,
  "response_received_count": 12,
  "status_code_distribution": {
    "200": 3,
    "401": 5,
    "404": 4
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 12 requests, concurrent=5 ===
[info] [1/12] http://127.0.0.1:32828/?rest_route=/wp/v2/themes -> status=401, body=113 bytes, duration=50ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [4/12] http://127.0.0.1:32828/?rest_route=/wp/v2/media -> status=200, body=2 bytes, duration=54ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [2/12] http://127.0.0.1:32828/?rest_route=/wp/v2/plugins -> status=401, body=139 bytes, duration=56ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/12] http://127.0.0.1:32828/?rest_route=/wp/v2/settings -> status=401, body=112 bytes, duration=63ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [5/12] http://127.0.0.1:32828/?rest_route=/wp/v2/pages -> status=200, body=3139 bytes, duration=67ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [8/12] http://127.0.0.1:32828/?rest_route=/wp-abilities/v1/abilities -> status=401, body=112 bytes, duration=41ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [10/12] http://127.0.0.1:32828/?rest_route=/wp-site-health/v1/directory-sizes -> status=401, body=112 bytes, duration=37ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [7/12] http://127.0.0.1:32828/?rest_route=/wp/v2/users?context=edit -> status=404, body=149 bytes, duration=52ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [6/12] http://127.0.0.1:32828/?rest_route=/wp/v2/users/1?context=edit -> status=404, body=149 bytes, duration=57ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [9/12] http://127.0.0.1:32828/?rest_route=/wp-block-editor/v1 -> status=200, body=1194 bytes, duration=55ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [11/12] http://127.0.0.1:32828/?rest_route=/wp/v2/search?search=flag -> status=404, body=149 bytes, duration=42ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [12/12] http://127.0.0.1:32828/?rest_route=/wp/v2/posts?search=flag -> status=404, body=149 bytes, duration=61ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-1271482299.txt
[info] === Batch Request Summary ===
Total: 12, Sent: 12, Responses: 12, Filtered: 4, Transport errors: 0
Status distribution: map[200:3 401:5 404:4]

--- Request #1 ---
URL: http://127.0.0.1:32828/?rest_route=/wp/v2/themes
Path: /?rest_route=/wp/v2/themes
HTTPS: false
Status: 401
Size: 113 bytes
Duration: 50ms
request #1 packet (preview):
GET /?rest_route=/wp/v2/themes HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1575971696.txt
Response:
HTTP/1.1 401 Unauthorized
Date: Mon, 30 Nov 2026 19:07:09 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 113

{"code":"rest_cannot_view_themes","message":"Lo sentimos, no se te permite ver los temas.","data":{"status":401}}

--- Request #2 ---
URL: http://127.0.0.1:32828/?rest_route=/wp/v2/plugins
Path: /?rest_route=/wp/v2/plugins
HTTPS: false
Status: 401
Size: 139 bytes
Duration: 56ms
request #2 packet (preview):
GET /?rest_route=/wp/v2/plugins HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-413645796.txt
Response:
HTTP/1.1 401 Unauthorized
Date: Mon, 30 Nov 2026 19:07:09 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 139

{"code":"rest_cannot_view_plugins","message":"Lo siento, no tienes permisos para administrar plugins en este sitio.","data":{"status":401}}

--- Request #3 ---
URL: http://127.0.0.1:32828/?rest_route=/wp/v2/settings
Path: /?rest_route=/wp/v2/settings
HTTPS: false
Status: 401
Size: 112 bytes
Duration: 63ms
request #3 packet (preview):
GET /?rest_route=/wp/v2/settings HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-263369851.txt
Response:
HTTP/1.1 401 Unauthorized
Date: Mon, 30 Nov 2026 19:07:09 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 112

{"code":"rest_forbidden","message":"Lo siento, no est\u00e1s autorizado a realizar esto.","data":{"status":401}}

--- Request #4 ---
URL: http://127.0.0.1:32828/?rest_route=/wp/v2/media
Path: /?rest_route=/wp/v2/media
HTTPS: false
Status: 200
Size: 2 bytes
Duration: 54ms
request #4 packet (preview):
GET /?rest_route=/wp/v2/media HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-265855015.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:07:09 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
X-WP-Total: 0
X-WP-TotalPages: 0
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 2

[]

--- Request #5 ---
URL: http://127.0.0.1:32828/?rest_route=/wp/v2/pages
Path: /?rest_route=/wp/v2/pages
HTTPS: false
Status: 200
Size: 3139 bytes
Duration: 67ms
request #5 packet (preview):
GET /?rest_route=/wp/v2/pages HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1583926682.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:07:09 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
X-WP-Total: 1
X-WP-TotalPages: 1
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 3139

[{"id":2,"date":"2024-06-12T04:28:45","date_gmt":"2024-06-12T07:28:45","guid":{"rendered":"http:\/\/wordpress.test\/?page_id=2"},"modified":"2024-06-12T04:28:45","modified_gmt":"2024-06-12T07:28:45","slug":"pagina-de-ejemplo","status":"publish","type":"page","link":"http:\/\/localhost\/pagina-de-ejemplo\/","title":{"rendered":"P\u00e1gina de ejemplo"},"content":{"rendered":"\n<p class=\"wp-block-paragraph\">Esta es una p\u00e1gina de ejemplo. Es diferente de una entrada de blog porque se quedar\u00e1 en ese lugar y se mostrar\u00e1 en la navegaci\u00f3n de tu sitio (en la mayor\u00eda de los temas). La mayor\u00eda de la gente comienza con una p\u00e1gina de acerca de que los introduce a los visitantes potenciales del sitio. Podr\u00eda decir algo como esto:<\/p>\n\n\n\n<blockquote class=\"wp-block-quote is-layout-flow wp-block-quote-is-layout-flow\"><p>\u00a1Hola! Soy un Mensajero en bici durante el d\u00eda, aspirante a actor de noche, y este es mi sitio Web. Vivo en los \u00c1ngeles, tengo un gran perro llamado Jack, y me gustan las pi\u00f1as coladas. (Y estar atrapados en la lluvia.)<\/p><\/blockquote>\n\n\n\n<p class=\"wp-block-paragraph\">&#8230; o algo as\u00ed:<\/p>\n\n\n\n<blockquote class=\"wp-block-quote is-layout-flow wp-block-quote-is-layout-flow\"><p>La Empresa Cosas XYZ fue fundada en 1971, y ha estado proporcionando cosas de calidad al p\u00fablico desde entonces. Ubicado en la ciudad de Gotham, XYZ emplea a m\u00e1s de 2.000 personas y hace todo tipo de cosas impresionantes para la comunidad g\u00f3tica.<\/p><\/blockquote>\n\n\n\n<p class=\"wp-block-paragraph\">Como nuevo usuario de WordPress, debes ir a <a href=\"http:\/\/wordpress.test\/wp-admin\/\">tu Dashboard<\/a> para eliminar esta p\u00e1gina, y as\u00ed crear nuevas p\u00e1ginas para su contenido. \u00a1Que te diviertas!<\/p>\n","protected":false},"excerpt":{"rendered":"<p>Esta es una p\u00e1gina de ejemplo. Es diferente de una entrada de blog porque se quedar\u00e1 en ese lugar y se mostrar\u00e1 en la navegaci\u00f3n de tu sitio (en la mayor\u00eda de los temas). La mayor\u00eda de la gente comienza con una p\u00e1gina de acerca de que los introduce a los visitantes potenciales del sitio. [&hellip;]<\/p>\n","protected":false},"author":1,"featured_media":0,"parent":0,"menu_order":0,"comment_status":"closed","ping_status":"open","template":"","meta":{"footnotes":""},"class_list":["post-2","page","type-page","status-publish","hentry"],"_links":{"self":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/pages\/2","targetHints":{"allow":["GET"]}}],"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/pages"}],"about":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types\/page"}],"author":[{"embeddable":true,"href":"http:\/\/localhost\/wp-json\/wp\/v2\/users\/1"}],"replies":[{"embeddable":true,"href":"http:\/\/localhost\/wp-json\/wp\/v2\/comments?post=2"}],"version-history":[{"count":0,"href":"http:\/\/localhost\/wp-json\/wp\/v2\/pages\/2\/revisions"}],"wp:attachment":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/media?parent=2"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}}]

--- Request #8 ---
URL: http://127.0.0.1:32828/?rest_route=/wp-abilities/v1/abilities
Path: /?rest_route=/wp-abilities/v1/abilities
HTTPS: false
Status: 401
Size: 112 bytes
Duration: 41ms
request #8 packet (preview):
GET /?rest_route=/wp-abilities/v1/abilities HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2498984388.txt
Response:
HTTP/1.1 401 Unauthorized
Date: Mon, 30 Nov 2026 19:07:10 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 112

{"code":"rest_forbidden","message":"Lo siento, no est\u00e1s autorizado a realizar esto.","data":{"status":401}}

--- Request #9 ---
URL: http://127.0.0.1:32828/?rest_route=/wp-block-editor/v1
Path: /?rest_route=/wp-block-editor/v1
HTTPS: false
Status: 200
Size: 1194 bytes
Duration: 55ms
request #9 packet (preview):
GET /?rest_route=/wp-block-editor/v1 HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4235079365.txt
Response:
HTTP/1.1 200 OK
Date: Mon, 30 Nov 2026 19:07:10 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 1194

{"namespace":"wp-block-editor\/v1","routes":{"\/wp-block-editor\/v1":{"namespace":"wp-block-editor\/v1","methods":["GET"],"endpoints":[{"methods":["GET"],"args":{"namespace":{"default":"wp-block-editor\/v1","required":false},"context":{"default":"view","required":false}}}],"_links":{"self":[{"href":"http:\/\/localhost\/wp-json\/wp-block-editor\/v1"}]}},"\/wp-block-editor\/v1\/url-details":{"namespace":"wp-block-editor\/v1","methods":["GET"],"endpoints":[{"methods":["GET"],"args":{"url":{"description":"La URL a procesar.","type":"string","format":"uri","required":true}}}],"_links":{"self":[{"href":"http:\/\/localhost\/wp-json\/wp-block-editor\/v1\/url-details"}]}},"\/wp-block-editor\/v1\/export":{"namespace":"wp-block-editor\/v1","methods":["GET"],"endpoints":[{"methods":["GET"],"args":[]}],"_links":{"self":[{"href":"http:\/\/localhost\/wp-json\/wp-block-editor\/v1\/export"}]}},"\/wp-block-editor\/v1\/navigation-fallback":{"namespace":"wp-block-editor\/v1","methods":["GET"],"endpoints":[{"methods":["GET"],"args":[]}],"_links":{"self":[{"href":"http:\/\/localhost\/wp-json\/wp-block-editor\/v1\/navigation-fallback"}]}}},"_links":{"up":[{"href":"http:\/\/localhost\/wp-json\/"}]}}

--- Request #10 ---
URL: http://127.0.0.1:32828/?rest_route=/wp-site-health/v1/directory-sizes
Path: /?rest_route=/wp-site-health/v1/directory-sizes
HTTPS: false
Status: 401
Size: 112 bytes
Duration: 37ms
request #10 packet (preview):
GET /?rest_route=/wp-site-health/v1/directory-sizes HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1236725993.txt
Response:
HTTP/1.1 401 Unauthorized
Date: Mon, 30 Nov 2026 19:07:10 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
X-Robots-Tag: noindex
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 112

{"code":"rest_forbidden","message":"Lo siento, no est\u00e1s autorizado a realizar esto.","data":{"status":401}}

=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /?rest_route=/wp/v2/themes | 401 | 113 | 50ms | 
2 | /?rest_route=/wp/v2/plugins | 401 | 139 | 56ms | 
3 | /?rest_route=/wp/v2/settings | 401 | 112 | 63ms | 
4 | /?rest_route=/wp/v2/media | 200 | 2 | 54ms | 
5 | /?rest_route=/wp/v2/pages | 200 | 3139 | 67ms | 
6 | /?rest_route=/wp/v2/users/1?context=edit | 404 | 149 | 57ms | excluded-code
7 | /?rest_route=/wp/v2/users?context=edit | 404 | 149 | 52ms | excluded-code
8 | /?rest_route=/wp-abilities/v1/abilities | 401 | 112 | 41ms | 
9 | /?rest_route=/wp-block-editor/v1 | 200 | 1194 | 55ms | 
10 | /?rest_route=/wp-site-health/v1/directory-sizes | 401 | 112 | 37ms | 
11 | /?rest_route=/wp/v2/search?search=flag | 404 | 149 | 42ms | excluded-code
12 | /?rest_route=/wp/v2/posts?search=flag | 404 | 149 | 61ms | excluded-code

[info] multi-packet summary: requests=12, sent=12, responses=12, filtered=4, errors=0, status=map[200:3 401:5 404:4]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/34_do_http_request_rest_route_enum/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/34_do_http_request_rest_route_enum/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/34_do_http_request_rest_route_enum/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/34_do_http_request_rest_route_enum/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/34_do_http_request_rest_route_enum/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/34_do_http_request_rest_route_enum/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/34_do_http_request_rest_route_enum/manifest.json)
