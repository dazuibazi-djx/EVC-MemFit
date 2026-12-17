# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1-2
- **Identifier**: check_contact_page_plugin_refs
- **Call ID**: 3IhvFYGFZtZj5YSdhyrYFbc4amX

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
regexp-match: /wp-content/plugins/[^"'\s>]+
show-request: "no"
timeout: 15
url: http://127.0.0.1:32805/index.php/contact/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32805/index.php/contact/)
[info] request packet (188 bytes):
GET /index.php/contact/ HTTP/1.1
Host: 127.0.0.1:32805
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32805 is open
[info] dns: 268ns, connect: 179.22µs, server: 60.967135ms, total: 89.140781ms
[info] response: HTTP/1.1 200 OK (body size: 164608)
[info] response packet [size:164974] saved to /home/djx/yakit-projects/temp/http-response-3408990027.txt
[info] response packet too large (164974 bytes), skip inline printing, see pattern match results below and saved file
[info] searching regexp pattern: /wp-content/plugins/[^"'\s>]+
[info] regexp match:
 425 | </div>
 426 | </footer></div>
 427 | <script type="speculationrules">
 428 > {"prefetch":[{"source":"document","where":{"and":[{"href_matches":"/*"},{"not":{"href_matches":["/wp-*.php","/wp-admin/*","/wp-content/uploads/*","/wp-content/*","/wp-content/plugins/*","/wp-content/themes/rock-tune/*","/*\\?(.+)"]}},{"not":{"selector_matches":"a[rel~=\"nofollow\"]"}},{"not":{"selector_matches":".no-prefetch, .no-prefetch a"}}]},"eagerness":"conservative"}]}
                                                                                                                                                                           ^~~~~~~~~~~~~~~~~~~~~~                                                                                                                                                                                               
 429 | </script>
 430 | <script data-wp-router-options="{&quot;loadOnClientNavigation&quot;:true}" fetchpriority="low" id="@wordpress/block-library/navigation/view-js-module" src="http://127.0.0.1:32805/wp-includes/js/dist/script-modules/block-library/navigation/view.min.js?ver=1bf28ded04f9f188bdcb" type="module"></script>
 431 | <script id="react-js" src="http://127.0.0.1:32805/wp-includes/js/dist/vendor/react.min.js?ver=18.3.1.1"></script>

``````````

## STDERR

(empty)
