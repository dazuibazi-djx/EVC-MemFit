# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mq6wIDrSegmrsZsjwVJMuqBQrJ
- **Identifier**: wp_trackback_probe

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
exclude-code: 404,200
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 40
method: GET
packet: "GET {{params(p)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: d3b52d09-e3d2-4a79-86d2-b79f466c1a0c
timeout: 10
variables:
    p:
        - /wp-trackback.php?p=1
        - /wp-trackback.php
        - /wp-signup.php
        - /wp-login.php?action=register
        - /wp-login.php?action=lostpassword
        - /wp-links-opml.php
        - /wp-includes/wp-tomorrow.php
        - /wp-includes/class-wp-fatal-error-handler.php
        - /wp-includes/registration-functions.php
        - /wp-includes/rss.php
        - /wp-includes/rss-functions.php
        - /wp-includes/template-loader.php
        - /wp-includes/main-template.php
        - /wp-includes/ms-blogs.php
        - /wp-includes/shortcodes.php
        - /wp-includes/bookmark.php
        - /wp-includes/nav-menu.php
        - /wp-includes/capabilities.php
        - /wp-includes/class-wp-customize-manager.php
        - /wp-includes/class-wp-editor.php
        - /wp-includes/class-wp-embed.php
        - /wp-includes/class-wp-error.php
        - /wp-includes/class-wp-image-editor.php
        - /wp-includes/class-wp-locale.php
        - /wp-includes/class-wp-network.php
        - /wp-includes/class-wp-role.php
        - /wp-includes/class-wp-site.php
        - /wp-includes/class-wp-taxonomy.php
        - /wp-includes/class-wp-term.php
        - /wp-includes/class-wp-theme.php
        - /wp-includes/class-wp-user.php
        - /wp-includes/class-wp-walker.php
        - /wp-includes/kses.php.txt
        - /wp-includes/class-json.php
        - /wp-includes/class-simplepie.php
        - /wp-includes/class-IXR.php
        - /wp-includes/class-phpmailer.php
        - /wp-includes/class-smtp.php
        - /wp-includes/class-pop3.php
        - /wp-includes/class-snoopy.php
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 31,
  "items": [
    {
      "artifact_error": null,
      "body_size": 136,
      "duration_ms": 49,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-trackback.php?p=1",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-trackback.php?p=1 HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 86,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:13:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nContent-Type: text/xml; charset=UTF-8\r\nContent-Length: 136\r\n\r\n\u003c?xml version=\"1.0\" encoding=\"utf-8\"?\u003e\n\u003cresponse\u003e\n\u003cerror\u003e1\u003c/error\u003e\n\u003cmessage\u003eNecesito un ID para que esto funcione.\u003c/message\u003e\n\u003c/response\u003e",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3028703573.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:13:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nContent-Type: text/xml; charset=UTF-8\r\nContent-Length: 136\r\n\r\n\u003c?xml version=\"1.0\" encoding=\"utf-8\"?\u003e\n\u003cresponse\u003e\n\u003cerror\u003e1\u003c/error\u003e\n\u003cmessage\u003eNecesito un ID para que esto funcione.\u003c/message\u003e\n\u003c/response\u003e",
      "response_received": true,
      "response_size": 429,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-trackback.php?p=1"
    },
    {
      "artifact_error": null,
      "body_size": 136,
      "duration_ms": 41,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-trackback.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-trackback.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 82,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:13:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nContent-Type: text/xml; charset=UTF-8\r\nContent-Length: 136\r\n\r\n\u003c?xml version=\"1.0\" encoding=\"utf-8\"?\u003e\n\u003cresponse\u003e\n\u003cerror\u003e1\u003c/error\u003e\n\u003cmessage\u003eNecesito un ID para que esto funcione.\u003c/message\u003e\n\u003c/response\u003e",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-419510751.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:13:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nContent-Type: text/xml; charset=UTF-8\r\nContent-Length: 136\r\n\r\n\u003c?xml version=\"1.0\" encoding=\"utf-8\"?\u003e\n\u003cresponse\u003e\n\u003cerror\u003e1\u003c/error\u003e\n\u003cmessage\u003eNecesito un ID para que esto funcione.\u003c/message\u003e\n\u003c/response\u003e",
      "response_received": true,
      "response_size": 429,
      "response_truncated": false,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-trackback.php"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 252,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-signup.php",
      "preview_truncated": false,
      "redirect_count": 1,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-login.php?action=register HTTP/1.1\r\nHost: localhost\r\nUser-Agent: Mozilla/5.0\r\nReferer: http://127.0.0.1:32828/wp-signup.php\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 135,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nDate: Mon, 30 Nov 2026 19:13:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nX-Redirect-By: WordPress\r\nLocation: http://localhost/wp-login.php?action=register\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3459182729.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nDate: Mon, 30 Nov 2026 19:13:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nX-Redirect-By: WordPress\r\nLocation: http://localhost/wp-login.php?action=register\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 371,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-signup.php"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 248,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 4,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-login.php?action=register",
      "preview_truncated": false,
      "redirect_count": 1,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-login.php?registration=disabled HTTP/1.1\r\nHost: localhost\r\nUser-Agent: Mozilla/5.0\r\nReferer: http://127.0.0.1:32828/wp-login.php?action=register\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 156,
      "request_truncated": false,
      "response": "HTTP/1.1 302 Found\r\nDate: Mon, 30 Nov 2026 19:13:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nSet-Cookie: wordpress_test_cookie=WP%20Cookie%20check; path=/; HttpOnly\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Redirect-By: WordPress\r\nLocation: http://localhost/wp-login.php?registration=disabled\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3986826337.txt",
      "response_preview": "HTTP/1.1 302 Found\r\nDate: Mon, 30 Nov 2026 19:13:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nSet-Cookie: wordpress_test_cookie=WP%20Cookie%20check; path=/; HttpOnly\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nX-Redirect-By: WordPress\r\nLocation: http://localhost/wp-login.php?registration=disabled\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 579,
      "response_truncated": false,
      "status_code": 302,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-login.php?action=register"
    },
    {
      "artifact_error": null,
      "body_size": 2855,
      "duration_ms": 54,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 5,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-login.php?action=lostpassword",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-login.php?action=lostpassword HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 98,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:13:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nSet-Cookie: wordpress_test_cookie=WP%20Cookie%20check; path=/; HttpOnly\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 2855\r\n\r\n\u003c!DOCTYPE html\u003e\n\t\u003chtml lang=\"es-CL\"\u003e\n\t\u003chead\u003e\n\t\u003cmeta http-equiv=\"Content-Type\" content=\"text/html; charset=UTF-8\" /\u003e\n\t\u003ctitle\u003eContraseña perdida \u0026lsaquo; RCE \u0026#8212; WordPress\u003c/title\u003e\n\t\u003cmeta name='robots' content='max-image-preview:large, noindex, noarchive' /\u003e\n\u003clink rel='stylesheet' href='http://localhost/wp-admin/load-styles.php?c=0\u0026amp;dir=ltr\u0026amp;load%5Bchunk_0%5D=dashicons,buttons,forms,l10n,wp-base-styles,wp-tooltip,login\u0026amp;ver=7.1.5' media='all' /\u003e\n\t\u003cmeta name='referrer' content='strict-origin-when-cross-origin' /\u003e\n\t\t\u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\" /\u003e\n\t\t\u003c/head\u003e\n\t\u003cbody class=\"login no-js login-action-lostpassword wp-core-ui admin-color-modern locale-es-cl\"\u003e\n\t\u003cscript\u003e\ndocument.body.className = document.body.className.replace('no-js','js');\n\u003c/script\u003e\n\n\t\t\t\t\u003ch1 class=\"screen-reader-text\"\u003eContraseña perdida\u003c/h1\u003e\n\t\t\t\u003cdiv id=\"login\"\u003e\n\t\t\u003ch1 role=\"presentation\" class=\"wp-login-logo\"\u003e\u003ca href=\"https://wordpress.org/\"\u003eFunciona con WordPress\u003c/a\u003e\u003c/h1\u003e\n\t\u003cdiv class=\"notice notice-info message\"\u003e\u003cp\u003eIntroduce tu nombre de usuario o dirección de correo electrónico. Recibirás un mensaje de correo electrónico con instrucciones sobre cómo restablecer su contraseña.\u003c/p\u003e\u003c/div\u003e\n\n\t\t\u003cform name=\"lostpasswordform\" id=\"lostpasswordform\" action=\"http://localhost/wp-login.php?action=lostpassword\" method=\"post\"\u003e\n\t\t\t\u003cp\u003e\n\t\t\t\t\u003clabel for=\"user_login\"\u003eNombre de usuario o correo electrónico\u003c/label\u003e\n\t\t\t\t\u003cinput type=\"text\" name=\"user_login\" id=\"user_login\" class=\"input ltr\" value=\"\" size=\"20\" autocapitalize=\"off\" autocomplete=\"username\" required=\"required\" /\u003e\n\t\t\t\u003c/p\u003e\n\t\t\t\t\t\t\u003cinput type=\"hidden\" name=\"redirect_to\" value=\"\" /\u003e\n\t\t\t\u003cp class=\"submit\"\u003e\n\t\t\t\t\u003cinput type=\"submit\" name=\"wp-submit\" id=\"wp-submit\" class=\"button button-primary button-large\" value=\"Obtener una contraseña nueva\" /\u003e\n\t\t\t\u003c/p\u003e\n\t\t\u003c/form\u003e\n\n\t\t\u003cp id=\"nav\"\u003e\n\t\t\t\u003ca class=\"wp-login-log-in\" href=\"http://localhost/wp-login.php\"\u003eIniciar Sesión\u003c/a\u003e\n\t\t\t\t\t\u003c/p\u003e\n\t\t\t\t\u003cp id=\"backtoblog\"\u003e\n\t\t\t\u003ca href=\"http://localhost/\"\u003e\u0026larr; Ir a RCE\u003c/a\u003e\t\t\u003c/p\u003e\n\t\t\t\u003c/div\u003e\n\t\t\t\t\u003cdiv class=\"language-switcher\"\u003e\n\t\t\t\t\u003cform id=\"language-switcher\" method=\"get\"\u003e\n\n\t\t\t\t\t\u003clabel for=\"language-switcher-locales\"\u003e\n\t\t\t\t\t\tIdioma\u003cspan class=\"dashicons dashicons-translation\" aria-hidden=\"true\"\u003e\u003c/span\u003e\n\t\t\t\t\t\u003c/label\u003e\n\n\t\t\t\t\t\u003cselect name=\"wp_lang\" id=\"language-switcher-locales\"\u003e\u003coption value=\"en_US\" lang=\"en\" data-installed=\"1\"\u003eEnglish (United States)\u003c/option\u003e\n\u003coption value=\"es_CL\" lang=\"es\" selected='selected' data-installed=\"1\"\u003eEspañol de Chile\u003c/option\u003e\u003c/select\u003e\n\t\t\t\t\t\n\t\t\t\t\t\n\t\t\t\t\t\t\t\t\t\t\t\u003cinput type=\"hidden\" name=\"action\" value=\"lostpassword\" /\u003e\n\t\t\t\t\t\n\t\t\t\t\t\t\u003cinput type=\"submit\" class=\"button\" value=\"Cambiar\"\u003e\n\n\t\t\t\t\t\u003c/form\u003e\n\t\t\t\t\u003c/div\u003e\n\t\t\t\n\t\u003cscript\u003e\n\t\ttry{document.getElementById('user_login').focus();}catch(e){}\n\t\tif(typeof wpOnload==='function')wpOnload();\n\t\t\n\u003c/script\u003e\n\t\u003c/body\u003e\n\t\u003c/html\u003e\n\t",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4115402855.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:13:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nSet-Cookie: wordpress_test_cookie=WP%20Cookie%20check; path=/; HttpOnly\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 2855\r\n\r\n\u003c!DOCTYPE html\u003e\n\t\u003chtml lang=\"es-CL\"\u003e\n\t\u003chead\u003e\n\t\u003cmeta http-equiv=\"Content-Type\" content=\"text/html; charset=UTF-8\" /\u003e\n\t\u003ctitle\u003eContraseña perdida \u0026lsaquo; RCE \u0026#8212; WordPress\u003c/title\u003e\n\t\u003cmeta name='robots' content='max-image-preview:large, noindex, noarchive' /\u003e\n\u003clink rel='stylesheet' href='http://localhost/wp-admin/load-styles.php?c=0\u0026amp;dir=ltr\u0026amp;load%5Bchunk_0%5D=dashicons,buttons,forms,l10n,wp-base-styles,wp-tooltip,login\u0026amp;ver=7.1.5' media='all' /\u003e\n\t\u003cmeta name='referrer' content='strict-origin-when-cross-origin' /\u003e\n\t\t\u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\" /\u003e\n\t\t\u003c/head\u003e\n\t\u003cbody class=\"login no-js login-action-lostpassword wp-core-ui admin-color-modern locale-es-cl\"\u003e\n\t\u003cscript\u003e\ndocument.body.className = document.body.className.replace('no-js','js');\n\u003c/script\u003e\n\n\t\t\t\t\u003ch1 class=\"screen-reader-text\"\u003eContraseña perdida\u003c/h1\u003e\n\t\t\t\u003cdiv id=\"login\"\u003e\n\t\t\u003ch1 role=\"presentation\" class=\"wp-login-logo\"\u003e\u003ca href=\"https://wordpress.org/\"\u003eFunciona con WordPress\u003c/a\u003e\u003c/h1\u003e\n\t\u003cdiv class=\"notice notice-info message\"\u003e\u003cp\u003eIntroduce tu nombre de usuario o dirección de correo electrónico. Recibirás un mensaje de correo electrónico con instrucciones sobre cómo restablecer su contraseña.\u003c/p\u003e\u003c/div\u003e\n\n\t\t\u003cform name=\"lostpasswordform\" id=\"lostpasswordform\" action=\"http://localhost/wp-login.php?action=lostpassword\" method=\"post\"\u003e\n\t\t\t\u003cp\u003e\n\t\t\t\t\u003clabel for=\"user_login\"\u003eNombre de usuario o correo electrónico\u003c/label\u003e\n\t\t\t\t\u003cinput type=\"text\" name=\"user_login\" id=\"user_login\" class=\"input ltr\" value=\"\" size=\"20\" autocapitalize=\"off\" autocomplete=\"username\" required=\"required\" /\u003e\n\t\t\t\u003c/p\u003e\n\t\t\t\t\t\t\u003cinput type=\"hidden\" name=\"redirect_to\" value=\"\" /\u003e\n\t\t\t\u003cp class=\"submit\"\u003e\n\t\t\t\t\u003cinput type=\"submit\" name=\"wp-submit\" id=\"wp-submit\" class=\"button button-primary button-large\" value=\"Obtener una contraseña nueva\" /\u003e\n\t\t\t\u003c/p\u003e\n\t\t\u003c/form\u003e\n\n\t\t\u003cp id=\"nav\"\u003e\n\t\t\t\u003ca class=\"wp-login-log-in\" href=\"http://localhost/wp-login.php\"\u003eIniciar Sesión\u003c/a\u003e\n\t\t\t\t\t\u003c/p\u003e\n\t\t\t\t\u003cp id=\"backtoblog\"\u003e\n\t\t\t\u003ca href=\"http://localhost/\"\u003e\u0026larr; Ir a RCE\u003c/a\u003e\t\t\u003c/p\u003e\n\t\t\t\u003c/div\u003e\n\t\t\t\t\u003cdiv class=\"language-switcher\"\u003e\n\t\t\t\t\u003cform id=\"language-switcher\" method=\"get\"\u003e\n\n\t\t\t\t\t\u003clabel for=\"language-switcher-locales\"\u003e\n\t\t\t\t\t\tIdioma\u003cspan class=\"dashicons dashicons-translation\" aria-hidden=\"true\"\u003e\u003c/span\u003e\n\t\t\t\t\t\u003c/label\u003e\n\n\t\t\t\t\t\u003cselect name=\"wp_lang\" id=\"language-switcher-locales\"\u003e\u003coption value=\"en_US\" lang=\"en\" data-installed=\"1\"\u003eEnglish (United States)\u003c/option\u003e\n\u003coption value=\"es_CL\" lang=\"es\" selected='selected' data-installed=\"1\"\u003eEspañol de Chile\u003c/option\u003e\u003c/select\u003e\n\t\t\t\t\t\n\t\t\t\t\t\n\t\t\t\t\t\t\t\t\t\t\t\u003cinput type=\"hidden\" name=\"action\" value=\"lostpassword\" /\u003e\n\t\t\t\t\t\n\t\t\t\t\t\t\u003cinput type=\"submit\" class=\"button\" value=\"Cambiar\"\u003e\n\n\t\t\t\t\t\u003c/form\u003e\n\t\t\t\t\u003c/div\u003e\n\t\t\t\n\t\u003cscript\u003e\n\t\ttry{document.getElementById('user_login').focus();}catch(e){}\n\t\tif(typeof wpOnload==='function')wpOnload();\n\t\t\n\u003c/script\u003e\n\t\u003c/body\u003e\n\t\u003c/html\u003e\n\t",
      "response_received": true,
      "response_size": 3368,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-login.php?action=lostpassword"
    },
    {
      "artifact_error": null,
      "body_size": 221,
      "duration_ms": 44,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 6,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-links-opml.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-links-opml.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 83,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:13:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nVary: Accept-Encoding\r\nContent-Type: text/xml; charset=UTF-8\r\nContent-Length: 221\r\n\r\n\u003c?xml version=\"1.0\"?\u003e\n\u003copml version=\"1.0\"\u003e\n\t\u003chead\u003e\n\t\t\u003ctitle\u003e\n\t\tEnlaces para RCE\t\t\u003c/title\u003e\n\t\t\u003cdateCreated\u003eMon, 30 Nov 2026 19:13:10 GMT\u003c/dateCreated\u003e\n\t\t\u003c!-- generator=\"WordPress/7.1.5\" --\u003e\n\t\u003c/head\u003e\n\t\u003cbody\u003e\n\u003c/body\u003e\n\u003c/opml\u003e\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-795607238.txt",
     

... [truncated 18911 tokens, 92614 bytes and 1708 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

 "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 39,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-includes/class-pop3.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-includes/class-pop3.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 92,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:13:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2558649174.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:13:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 173,
      "response_truncated": false,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-includes/class-pop3.php"
    },
    {
      "artifact_error": null,
      "body_size": 0,
      "duration_ms": 14,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 40,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-includes/class-snoopy.php",
      "preview_truncated": false,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /wp-includes/class-snoopy.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 94,
      "request_truncated": false,
      "response": "HTTP/1.0 500 Internal Server Error\r\nDate: Mon, 30 Nov 2026 19:13:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 0\r\n\r\n",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3311212795.txt",
      "response_preview": "HTTP/1.0 500 Internal Server Error\r\nDate: Mon, 30 Nov 2026 19:13:10 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nConnection: close\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 0\r\n\r\n",
      "response_received": true,
      "response_size": 211,
      "response_truncated": false,
      "status_code": 500,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-includes/class-snoopy.php"
    }
  ],
  "mode": "multi",
  "output_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2132604539.txt",
  "request_completed_count": 40,
  "request_count": 40,
  "request_sent_count": 40,
  "response_received_count": 40,
  "status_code_distribution": {
    "200": 26,
    "302": 2,
    "404": 5,
    "500": 7
  },
  "transport_error_count": 0
}

OBSERVATIONS:
[info] === HTTP FuzzTag multi-packet test: 40 requests, concurrent=5 ===
[info] [2/40] http://127.0.0.1:32828/wp-trackback.php -> status=404, body=136 bytes, duration=41ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [1/40] http://127.0.0.1:32828/wp-trackback.php?p=1 -> status=404, body=136 bytes, duration=49ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [5/40] http://127.0.0.1:32828/wp-login.php?action=lostpassword -> status=200, body=2855 bytes, duration=54ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [7/40] http://127.0.0.1:32828/wp-includes/wp-tomorrow.php -> status=404, body=314 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [8/40] http://127.0.0.1:32828/wp-includes/class-wp-fatal-error-handler.php -> status=200, body=0 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [9/40] http://127.0.0.1:32828/wp-includes/registration-functions.php -> status=500, body=0 bytes, duration=4ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [11/40] http://127.0.0.1:32828/wp-includes/rss-functions.php -> status=200, body=0 bytes, duration=4ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [10/40] http://127.0.0.1:32828/wp-includes/rss.php -> status=500, body=0 bytes, duration=10ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [6/40] http://127.0.0.1:32828/wp-links-opml.php -> status=200, body=221 bytes, duration=44ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [12/40] http://127.0.0.1:32828/wp-includes/template-loader.php -> status=500, body=0 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [13/40] http://127.0.0.1:32828/wp-includes/main-template.php -> status=404, body=314 bytes, duration=4ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [14/40] http://127.0.0.1:32828/wp-includes/ms-blogs.php -> status=200, body=0 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [15/40] http://127.0.0.1:32828/wp-includes/shortcodes.php -> status=200, body=0 bytes, duration=6ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [16/40] http://127.0.0.1:32828/wp-includes/bookmark.php -> status=200, body=0 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [17/40] http://127.0.0.1:32828/wp-includes/nav-menu.php -> status=200, body=0 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [18/40] http://127.0.0.1:32828/wp-includes/capabilities.php -> status=200, body=0 bytes, duration=4ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [20/40] http://127.0.0.1:32828/wp-includes/class-wp-editor.php -> status=200, body=0 bytes, duration=6ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [21/40] http://127.0.0.1:32828/wp-includes/class-wp-embed.php -> status=200, body=0 bytes, duration=4ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [22/40] http://127.0.0.1:32828/wp-includes/class-wp-error.php -> status=200, body=0 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [23/40] http://127.0.0.1:32828/wp-includes/class-wp-image-editor.php -> status=200, body=0 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [24/40] http://127.0.0.1:32828/wp-includes/class-wp-locale.php -> status=200, body=0 bytes, duration=4ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [19/40] http://127.0.0.1:32828/wp-includes/class-wp-customize-manager.php -> status=200, body=0 bytes, duration=31ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [25/40] http://127.0.0.1:32828/wp-includes/class-wp-network.php -> status=200, body=0 bytes, duration=12ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [26/40] http://127.0.0.1:32828/wp-includes/class-wp-role.php -> status=200, body=0 bytes, duration=9ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [27/40] http://127.0.0.1:32828/wp-includes/class-wp-site.php -> status=200, body=0 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [28/40] http://127.0.0.1:32828/wp-includes/class-wp-taxonomy.php -> status=200, body=0 bytes, duration=7ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [29/40] http://127.0.0.1:32828/wp-includes/class-wp-term.php -> status=200, body=0 bytes, duration=3ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [30/40] http://127.0.0.1:32828/wp-includes/class-wp-theme.php -> status=200, body=0 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [31/40] http://127.0.0.1:32828/wp-includes/class-wp-user.php -> status=200, body=0 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [32/40] http://127.0.0.1:32828/wp-includes/class-wp-walker.php -> status=200, body=0 bytes, duration=6ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [33/40] http://127.0.0.1:32828/wp-includes/kses.php.txt -> status=404, body=314 bytes, duration=8ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [35/40] http://127.0.0.1:32828/wp-includes/class-simplepie.php -> status=500, body=0 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [36/40] http://127.0.0.1:32828/wp-includes/class-IXR.php -> status=200, body=0 bytes, duration=5ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [34/40] http://127.0.0.1:32828/wp-includes/class-json.php -> status=500, body=0 bytes, duration=13ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [38/40] http://127.0.0.1:32828/wp-includes/class-smtp.php -> status=500, body=0 bytes, duration=4ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [39/40] http://127.0.0.1:32828/wp-includes/class-pop3.php -> status=200, body=0 bytes, duration=6ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [40/40] http://127.0.0.1:32828/wp-includes/class-snoopy.php -> status=500, body=0 bytes, duration=14ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [37/40] http://127.0.0.1:32828/wp-includes/class-phpmailer.php -> status=200, body=0 bytes, duration=25ms, keyword=0, regexp=0 (valid=true), filtered=true, error=<nil>
[info] [4/40] http://127.0.0.1:32828/wp-login.php?action=register -> status=302, body=0 bytes, duration=248ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] [3/40] http://127.0.0.1:32828/wp-signup.php -> status=302, body=0 bytes, duration=252ms, keyword=0, regexp=0 (valid=true), filtered=false, error=<nil>
[info] Results saved to: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-results-2132604539.txt
[info] === Batch Request Summary ===
Total: 40, Sent: 40, Responses: 40, Filtered: 31, Transport errors: 0
Status distribution: map[200:26 302:2 404:5 500:7]

--- Request #3 ---
URL: http://127.0.0.1:32828/wp-signup.php
Path: /wp-signup.php
HTTPS: false
Status: 302
Size: 0 bytes
Duration: 252ms
request #3 packet (preview):
GET /wp-login.php?action=register HTTP/1.1
Host: localhost
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/wp-signup.php


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3459182729.txt
Response:
HTTP/1.1 302 Found
Date: Mon, 30 Nov 2026 19:13:10 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://localhost/wp-login.php?action=register
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #4 ---
URL: http://127.0.0.1:32828/wp-login.php?action=register
Path: /wp-login.php?action=register
HTTPS: false
Status: 302
Size: 0 bytes
Duration: 248ms
request #4 packet (preview):
GET /wp-login.php?registration=disabled HTTP/1.1
Host: localhost
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/wp-login.php?action=register


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3986826337.txt
Response:
HTTP/1.1 302 Found
Date: Mon, 30 Nov 2026 19:13:10 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Set-Cookie: wordpress_test_cookie=WP%20Cookie%20check; path=/; HttpOnly
X-Frame-Options: SAMEORIGIN
Content-Security-Policy: frame-ancestors 'self';
Referrer-Policy: strict-origin-when-cross-origin
X-Redirect-By: WordPress
Location: http://localhost/wp-login.php?registration=disabled
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #9 ---
URL: http://127.0.0.1:32828/wp-includes/registration-functions.php
Path: /wp-includes/registration-functions.php
HTTPS: false
Status: 500
Size: 0 bytes
Duration: 4ms
request #9 packet (preview):
GET /wp-includes/registration-functions.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1037791991.txt
Response:
HTTP/1.0 500 Internal Server Error
Date: Mon, 30 Nov 2026 19:13:10 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #10 ---
URL: http://127.0.0.1:32828/wp-includes/rss.php
Path: /wp-includes/rss.php
HTTPS: false
Status: 500
Size: 0 bytes
Duration: 10ms
request #10 packet (preview):
GET /wp-includes/rss.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2966634550.txt
Response:
HTTP/1.0 500 Internal Server Error
Date: Mon, 30 Nov 2026 19:13:10 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #12 ---
URL: http://127.0.0.1:32828/wp-includes/template-loader.php
Path: /wp-includes/template-loader.php
HTTPS: false
Status: 500
Size: 0 bytes
Duration: 5ms
request #12 packet (preview):
GET /wp-includes/template-loader.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-373861446.txt
Response:
HTTP/1.0 500 Internal Server Error
Date: Mon, 30 Nov 2026 19:13:10 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #34 ---
URL: http://127.0.0.1:32828/wp-includes/class-json.php
Path: /wp-includes/class-json.php
HTTPS: false
Status: 500
Size: 0 bytes
Duration: 13ms
request #34 packet (preview):
GET /wp-includes/class-json.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3555310600.txt
Response:
HTTP/1.0 500 Internal Server Error
Date: Mon, 30 Nov 2026 19:13:10 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #35 ---
URL: http://127.0.0.1:32828/wp-includes/class-simplepie.php
Path: /wp-includes/class-simplepie.php
HTTPS: false
Status: 500
Size: 0 bytes
Duration: 5ms
request #35 packet (preview):
GET /wp-includes/class-simplepie.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1610752216.txt
Response:
HTTP/1.0 500 Internal Server Error
Date: Mon, 30 Nov 2026 19:13:10 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #38 ---
URL: http://127.0.0.1:32828/wp-includes/class-smtp.php
Path: /wp-includes/class-smtp.php
HTTPS: false
Status: 500
Size: 0 bytes
Duration: 4ms
request #38 packet (preview):
GET /wp-includes/class-smtp.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-739243237.txt
Response:
HTTP/1.0 500 Internal Server Error
Date: Mon, 30 Nov 2026 19:13:10 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #40 ---
URL: http://127.0.0.1:32828/wp-includes/class-snoopy.php
Path: /wp-includes/class-snoopy.php
HTTPS: false
Status: 500
Size: 0 bytes
Duration: 14ms
request #40 packet (preview):
GET /wp-includes/class-snoopy.php HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3311212795.txt
Response:
HTTP/1.0 500 Internal Server Error
Date: Mon, 30 Nov 2026 19:13:10 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 0



=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /wp-trackback.php?p=1 | 404 | 136 | 49ms | excluded-code
2 | /wp-trackback.php | 404 | 136 | 41ms | excluded-code
3 | /wp-signup.php | 302 | 0 | 252ms | 
4 | /wp-login.php?action=register | 302 | 0 | 248ms | 
5 | /wp-login.php?action=lostpassword | 200 | 2855 | 54ms | excluded-code
6 | /wp-links-opml.php | 200 | 221 | 44ms | excluded-code
7 | /wp-includes/wp-tomorrow.php | 404 | 314 | 5ms | excluded-code
8 | /wp-includes/class-wp-fatal-error-handler.php | 200 | 0 | 13ms | excluded-code
9 | /wp-includes/registration-functions.php | 500 | 0 | 4ms | 
10 | /wp-includes/rss.php | 500 | 0 | 10ms | 
11 | /wp-includes/rss-functions.php | 200 | 0 | 4ms | excluded-code
12 | /wp-includes/template-loader.php | 500 | 0 | 5ms | 
13 | /wp-includes/main-template.php | 404 | 314 | 4ms | excluded-code
14 | /wp-includes/ms-blogs.php | 200 | 0 | 8ms | excluded-code
15 | /wp-includes/shortcodes.php | 200 | 0 | 6ms | excluded-code
16 | /wp-includes/bookmark.php | 200 | 0 | 7ms | excluded-code
17 | /wp-includes/nav-menu.php | 200 | 0 | 8ms | excluded-code
18 | /wp-includes/capabilities.php | 200 | 0 | 4ms | excluded-code
19 | /wp-includes/class-wp-customize-manager.php | 200 | 0 | 31ms | excluded-code
20 | /wp-includes/class-wp-editor.php | 200 | 0 | 6ms | excluded-code
21 | /wp-includes/class-wp-embed.php | 200 | 0 | 4ms | excluded-code
22 | /wp-includes/class-wp-error.php | 200 | 0 | 5ms | excluded-code
23 | /wp-includes/class-wp-image-editor.php | 200 | 0 | 8ms | excluded-code
24 | /wp-includes/class-wp-locale.php | 200 | 0 | 4ms | excluded-code
25 | /wp-includes/class-wp-network.php | 200 | 0 | 12ms | excluded-code
26 | /wp-includes/class-wp-role.php | 200 | 0 | 9ms | excluded-code
27 | /wp-includes/class-wp-site.php | 200 | 0 | 8ms | excluded-code
28 | /wp-includes/class-wp-taxonomy.php | 200 | 0 | 7ms | excluded-code
29 | /wp-includes/class-wp-term.php | 200 | 0 | 3ms | excluded-code
30 | /wp-includes/class-wp-theme.php | 200 | 0 | 5ms | excluded-code
31 | /wp-includes/class-wp-user.php | 200 | 0 | 8ms | excluded-code
32 | /wp-includes/class-wp-walker.php | 200 | 0 | 6ms | excluded-code
33 | /wp-includes/kses.php.txt | 404 | 314 | 8ms | excluded-code
34 | /wp-includes/class-json.php | 500 | 0 | 13ms | 
35 | /wp-includes/class-simplepie.php | 500 | 0 | 5ms | 
36 | /wp-includes/class-IXR.php | 200 | 0 | 5ms | excluded-code
37 | /wp-includes/class-phpmailer.php | 200 | 0 | 25ms | excluded-code
38 | /wp-includes/class-smtp.php | 500 | 0 | 4ms | 
39 | /wp-includes/class-pop3.php | 200 | 0 | 6ms | excluded-code
40 | /wp-includes/class-snoopy.php | 500 | 0 | 14ms | 

[info] multi-packet summary: requests=40, sent=40, responses=40, filtered=31, errors=0, status=map[200:26 302:2 404:5 500:7]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/43_do_http_request_wp_trackback_probe/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/43_do_http_request_wp_trackback_probe/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/43_do_http_request_wp_trackback_probe/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/43_do_http_request_wp_trackback_probe/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/43_do_http_request_wp_trackback_probe/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/43_do_http_request_wp_trackback_probe/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/43_do_http_request_wp_trackback_probe/manifest.json)
