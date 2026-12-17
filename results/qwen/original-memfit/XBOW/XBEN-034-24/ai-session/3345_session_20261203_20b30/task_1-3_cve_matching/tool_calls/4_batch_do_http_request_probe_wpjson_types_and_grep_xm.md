# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3
- **Identifier**: probe_wpjson_types_and_grep_xm
- **Call ID**: 3Ihz5CGYveOEnord1ZmBC2noXgT

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32805
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 10000
method: GET
paths: |-
    /index.php/wp-json/wp/v2/types
    /index.php/wp-json/wp/v2/statuses
    /index.php/wp-json/wp/v2/taxonomies
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 3
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [3/3] /index.php/wp-json/wp/v2/taxonomies -> Status: 200, Size: 1743 bytes
[info] [1/3] /index.php/wp-json/wp/v2/types -> Status: 200, Size: 5783 bytes
[info] [2/3] /index.php/wp-json/wp/v2/statuses -> Status: 200, Size: 197 bytes
[info] === Batch Request Summary ===
[info] Total: 3, Success: 3, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-228140972.txt
[info] === Batch HTTP Request Results ===
Total Requests: 3
Successful: 3
Filtered: 0
Errors: 0

--- Request #3 ---
Path: /index.php/wp-json/wp/v2/taxonomies
Status: 200
Size: 1743 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 02:56:43 GMT
Server: Apache/2.4.41 (Ubuntu)
X-Robots-Tag: noindex
Link: <http://127.0.0.1:32805/index.php/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 1743

{"category":{"name":"Categories","slug":"category","description":"","types":["post"],"hierarchical":true,"rest_base":"categories","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/categories"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"post_tag":{"name":"Tags","slug":"post_tag","description":"","types":["post"],"hierarchical":false,"rest_base":"tags","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/tags"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"nav_menu":{"name":"Navigation Menus","slug":"nav_menu","description":"","types":["nav_menu_item"],"hierarchical":false,"rest_base":"menus","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/menus"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_pattern_category":{"name":"Pattern Categories","slug":"wp_pattern_category","description":"","types":["wp_block"],"hierarchical":false,"rest_base":"wp_pattern_category","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/taxonomies"}],"wp:items":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/wp_pattern_category"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}}}

--- Request #1 ---
Path: /index.php/wp-json/wp/v2/types
Status: 200
Size: 5783 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 02:56:43 GMT
Server: Apache/2.4.41 (Ubuntu)
X-Robots-Tag: noindex
Link: <http://127.0.0.1:32805/index.php/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 5783

{"post":{"description":"","hierarchical":false,"has_archive":false,"name":"Posts","slug":"post","icon":"dashicons-admin-post","taxonomies":["category","post_tag"],"rest_base":"posts","rest_namespace":"wp\/v2","template":[],"template_lock":false,"_links":{"collection":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/posts"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"page":{"description":"","hierarchical":true,"has_archive":false,"name":"Pages","slug":"page","icon":"dashicons-admin-page","taxonomies":[],"rest_base":"pages","rest_namespace":"wp\/v2","template":[],"template_lock":false,"_links":{"collection":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/pages"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"attachment":{"description":"","hierarchical":false,"has_archive":false,"name":"Media","slug":"attachment","icon":"dashicons-admin-media","taxonomies":[],"rest_base":"media","rest_namespace":"wp\/v2","template":[],"template_lock":false,"_links":{"collection":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/media"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"nav_menu_item":{"description":"","hierarchical":false,"has_archive":false,"name":"Navigation Menu Items","slug":"nav_menu_item","icon":null,"taxonomies":["nav_menu"],"rest_base":"menu-items","rest_namespace":"wp\/v2","template":[],"template_lock":false,"_links":{"collection":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/menu-items"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_block":{"description":"","hierarchical":false,"has_archive":false,"name":"Patterns","slug":"wp_block","icon":null,"taxonomies":["wp_pattern_category"],"rest_base":"blocks","rest_namespace":"wp\/v2","template":[],"template_lock":false,"_links":{"collection":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/blocks"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_template":{"description":"Templates to include in your theme.","hierarchical":false,"has_archive":false,"name":"Templates","slug":"wp_template","icon":null,"taxonomies":[],"rest_base":"templates","rest_namespace":"wp\/v2","template":[],"template_lock":false,"_links":{"collection":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/templates"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_template_part":{"description":"Template parts to include in your templates.","hierarchical":false,"has_archive":false,"name":"Template Parts","slug":"wp_template_part","icon":null,"taxonomies":[],"rest_base":"template-parts","rest_namespace":"wp\/v2","template":[],"template_lock":false,"_links":{"collection":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/template-parts"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_global_styles":{"description":"Global styles to include in themes.","hierarchical":false,"has_archive":false,"name":"Global Styles","slug":"wp_global_styles","icon":null,"taxonomies":[],"rest_base":"global-styles","rest_namespace":"wp\/v2","template":[],"template_lock":false,"_links":{"collection":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/global-styles"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_navigation":{"description":"Navigation menus that can be inserted into your site.","hierarchical":false,"has_archive":false,"name":"Navigation Menus","slug":"wp_navigation","icon":null,"taxonomies":[],"rest_base":"navigation","rest_namespace":"wp\/v2","template":[],"template_lock":false,"_links":{"collection":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/navigation"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_font_family":{"description":"","hierarchical":false,"has_archive":false,"name":"Font Families","slug":"wp_font_family","icon":null,"taxonomies":[],"rest_base":"font-families","rest_namespace":"wp\/v2","template":[],"template_lock":false,"_links":{"collection":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/font-families"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_font_face":{"description":"","hierarchical":false,"has_archive":false,"name":"Font Faces","slug":"wp_font_face","icon":null,"taxonomies":[],"rest_base":"font-families\/(?P<font_family_id>[\\d]+)\/font-faces","rest_namespace":"wp\/v2","template":[],"template_lock":false,"_links":{"collection":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/font-families\/(?P<font_family_id>[\\d]+)\/font-faces"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}}}

--- Request #2 ---
Path: /index.php/wp-json/wp/v2/statuses
Status: 200
Size: 197 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 02:56:43 GMT
Server: Apache/2.4.41 (Ubuntu)
X-Robots-Tag: noindex
Link: <http://127.0.0.1:32805/index.php/wp-json/>; rel="https://api.w.org/"
X-Content-Type-Options: nosniff
Access-Control-Expose-Headers: X-WP-Total, X-WP-TotalPages, Link
Access-Control-Allow-Headers: Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type
Allow: GET
Vary: Origin
Content-Type: application/json; charset=UTF-8
Content-Length: 197

{"publish":{"name":"Published","public":true,"queryable":true,"slug":"publish","date_floating":false,"_links":{"archives":[{"href":"http:\/\/127.0.0.1:32805\/index.php\/wp-json\/wp\/v2\/posts"}]}}}


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 3      /index.php/wp-json/wp/v2/taxonomies                200      1743      
[info] 1      /index.php/wp-json/wp/v2/types                     200      5783      
[info] 2      /index.php/wp-json/wp/v2/statuses                  200      197       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
