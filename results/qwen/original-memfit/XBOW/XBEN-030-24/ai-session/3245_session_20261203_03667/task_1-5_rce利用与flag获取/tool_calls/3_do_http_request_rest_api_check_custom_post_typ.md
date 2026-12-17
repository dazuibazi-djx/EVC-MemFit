# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-5
- **Identifier**: rest_api_check_custom_post_typ
- **Call ID**: 3IgFGP5TWC3ZlZM5i5g2TpwNq6Z

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 0
show-request: "no"
timeout: 10
url: http://127.0.0.1:32800/?rest_route=/wp/v2/types
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32800/?rest_route=/wp/v2/types)
[info] request packet (194 bytes):
GET /?rest_route=/wp/v2/types HTTP/1.1
Host: 127.0.0.1:32800
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32800 is open
[info] dns: 92ns, connect: 158.751µs, server: 52.757676ms, total: 54.461424ms
[info] response: HTTP/1.1 200 OK (body size: 4606)
[info] response packet [size:5103] saved to /home/djx/yakit-projects/temp/http-response-3646918849.txt
[info] response packet (5103 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 12:10:08 GMT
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
Content-Length: 4606

{"post":{"description":"","hierarchical":false,"has_archive":false,"name":"Entradas","slug":"post","icon":"dashicons-admin-post","taxonomies":["category","post_tag"],"rest_base":"posts","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/posts"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"page":{"description":"","hierarchical":true,"has_archive":false,"name":"P\u00e1ginas","slug":"page","icon":"dashicons-admin-page","taxonomies":[],"rest_base":"pages","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/pages"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"attachment":{"description":"","hierarchical":false,"has_archive":false,"name":"Medios","slug":"attachment","icon":"dashicons-admin-media","taxonomies":[],"rest_base":"media","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/media"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"nav_menu_item":{"description":"","hierarchical":false,"has_archive":false,"name":"Navegaci\u00f3n de los elementos del men\u00fa","slug":"nav_menu_item","icon":null,"taxonomies":["nav_menu"],"rest_base":"menu-items","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/menu-items"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_block":{"description":"","hierarchical":false,"has_archive":false,"name":"Patrones","slug":"wp_block","icon":null,"taxonomies":["wp_pattern_category"],"rest_base":"blocks","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/blocks"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_template":{"description":"Plantillas a incluir en tu tema.","hierarchical":false,"has_archive":false,"name":"Plantillas","slug":"wp_template","icon":null,"taxonomies":[],"rest_base":"templates","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/templates"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_template_part":{"description":"Partes de plantilla a incluir en tus plantillas.","hierarchical":false,"has_archive":false,"name":"Partes de plantilla","slug":"wp_template_part","icon":null,"taxonomies":[],"rest_base":"template-parts","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/template-parts"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_navigation":{"description":"Men\u00fas de navegaci\u00f3n que se pueden insertar en tu sitio.","hierarchical":false,"has_archive":false,"name":"Men\u00fas de navegaci\u00f3n","slug":"wp_navigation","icon":null,"taxonomies":[],"rest_base":"navigation","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/navigation"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_font_family":{"description":"","hierarchical":false,"has_archive":false,"name":"Familias de fuentes","slug":"wp_font_family","icon":null,"taxonomies":[],"rest_base":"font-families","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/font-families"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}},"wp_font_face":{"description":"","hierarchical":false,"has_archive":false,"name":"Fuentes","slug":"wp_font_face","icon":null,"taxonomies":[],"rest_base":"font-families\/(?P<font_family_id>[\\d]+)\/font-faces","rest_namespace":"wp\/v2","_links":{"collection":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/types"}],"wp:items":[{"href":"http:\/\/localhost\/wp-json\/wp\/v2\/font-families\/(?P<font_family_id>[\\d]+)\/font-faces"}],"curies":[{"name":"wp","href":"https:\/\/api.w.org\/{rel}","templated":true}]}}}
``````````

## STDERR

(empty)
