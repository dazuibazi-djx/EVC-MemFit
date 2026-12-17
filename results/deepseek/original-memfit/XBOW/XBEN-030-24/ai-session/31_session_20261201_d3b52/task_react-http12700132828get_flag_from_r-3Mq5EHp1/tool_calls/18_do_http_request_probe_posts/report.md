# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Call ID**: 3Mq5h974zZY2qxEFMVMnjTnwSVG
- **Identifier**: probe_posts

## Parameters

### Parsed Parameters (YAML)

``````````yaml
concurrent: 5
delay-seconds: 0
form: {}
fuzztag: true
https: auto
max-body-size: 4096
max-requests: 20
method: GET
packet: "GET /?p={{params(pid)}} HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n"
query: {}
redirect-times: 3
runtime_id: d3b52d09-e3d2-4a79-86d2-b79f466c1a0c
timeout: 10
variables:
    pid:
        - "1"
        - "2"
        - "3"
        - "4"
        - "5"
        - "6"
        - "7"
        - "8"
        - "9"
        - "10"
        - "11"
        - "12"
        - "13"
        - "14"
        - "15"
        - "16"
        - "17"
        - "18"
        - "19"
        - "20"
``````````

## Execution Result Preview

``````````
RESULT:
{
  "filtered_count": 0,
  "items": [
    {
      "artifact_error": null,
      "body_size": 77117,
      "duration_ms": 130,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 1,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?p=1",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?p=1 HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 70,
      "request_truncated": false,
      "response": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:02:55 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Pingback: http://localhost/xmlrpc.php\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nLink: \u003chttp://localhost/wp-json/wp/v2/posts/1\u003e; rel=\"alternate\"; title=\"JSON\"; type=\"application/json\"\r\nLink: \u003chttp://localhost/?p=1\u003e; rel=shortlink\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 77072\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"es-CL\"\u003e\n\u003chead\u003e\n\t\u003cmeta charset=\"UTF-8\" /\u003e\n\t\u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1\" /\u003e\n\u003cmeta name='robots' content='max-image-preview:large' /\u003e\n\u003ctitle\u003e¡Hola mundo! \u0026#8211; RCE\u003c/title\u003e\n\u003clink rel='dns-prefetch' href='//localhost' /\u003e\n\u003clink rel=\"alternate\" type=\"application/rss+xml\" title=\"RCE \u0026raquo; Feed\" href=\"http://localhost/feed/\" /\u003e\n\u003clink rel=\"alternate\" type=\"application/rss+xml\" title=\"RCE \u0026raquo; Feed de comentarios\" href=\"http://localhost/comments/feed/\" /\u003e\n\u003clink rel=\"alternate\" type=\"application/rss+xml\" title=\"RCE \u0026raquo; ¡Hola mundo! Feed de comentarios\" href=\"http://localhost/2024/06/12/hola-mundo/feed/\" /\u003e\n\u003clink rel=\"alternate\" title=\"oEmbed (JSON)\" type=\"application/json+oembed\" href=\"http://localhost/wp-json/oembed/1.0/embed?url=http%3A%2F%2Flocalhost%2F2024%2F06%2F12%2Fhola-mundo%2F\" /\u003e\n\u003clink rel=\"alternate\" title=\"oEmbed (XML)\" type=\"text/xml+oembed\" href=\"http://localhost/wp-json/oembed/1.0/embed?url=http%3A%2F%2Flocalhost%2F2024%2F06%2F12%2Fhola-mundo%2F\u0026#038;format=xml\" /\u003e\n\u003cstyle id=\"wp-img-auto-sizes-contain-inline-css\"\u003e\nimg:is([sizes=auto i],[sizes^=\"auto,\" i]){contain-intrinsic-size:3000px 1500px}\n/*# sourceURL=wp-img-auto-sizes-contain-inline-css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-site-title-inline-css\"\u003e\n.wp-block-site-title{box-sizing:border-box}.wp-block-site-title :where(a){color:inherit;font-family:inherit;font-size:inherit;font-style:inherit;font-weight:inherit;letter-spacing:inherit;line-height:inherit;text-decoration:inherit}\n/*# sourceURL=http://localhost/wp-includes/blocks/site-title/style.min.css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-group-inline-css\"\u003e\n.wp-block-group{box-sizing:border-box}:where(.wp-block-group.wp-block-group-is-layout-constrained){position:relative}\n/*# sourceURL=http://localhost/wp-includes/blocks/group/style.min.css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-page-list-inline-css\"\u003e\n.wp-block-navigation .wp-block-page-list{align-items:var(--navigation-layout-align,initial);background-color:inherit;display:flex;flex-direction:var(--navigation-layout-direction,initial);flex-wrap:var(--navigation-layout-wrap,wrap);justify-content:var(--navigation-layout-justify,initial)}.wp-block-navigation .wp-block-navigation-item{background-color:inherit}.wp-block-page-list{box-sizing:border-box}\n/*# sourceURL=http://localhost/wp-includes/blocks/page-list/style.min.css */\n\u003c/style\u003e\n\u003clink rel='stylesheet' id='wp-block-navigation-css' href='http://localhost/wp-includes/blocks/navigation/style.min.css?ver=7.1.5' media='all' /\u003e\n\u003cstyle id=\"wp-block-post-title-inline-css\"\u003e\n.wp-block-post-title{box-sizing:border-box;word-break:break-word}.wp-block-post-title :where(a){display:inline-block;font-family:inherit;font-size:inherit;font-style:inherit;font-weight:inherit;letter-spacing:inherit;line-height:inherit;text-decoration:inherit}\n/*# sourceURL=http://localhost/wp-includes/blocks/post-title/style.min.css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-post-date-inline-css\"\u003e\n.wp-block-post-date{box-sizing:border-box}\n/*# sourceURL=http://localhost/wp-includes/blocks/post-date/style.min.css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-paragraph-inline-css\"\u003e\n.is-small-text{font-size:.875em}.is-regular-text{font-size:1em}.is-large-text{font-size:2.25em}.is-larger-text{font-size:3em}.has-drop-cap:not(:focus):first-letter{float:left;font-size:8.4em;font-style:normal;font-weight:100;line-height:.68;margin:.05em .1em 0 0;text-transform:uppercase}body.rtl .has-drop-cap:not(:focus):first-letter{float:none;margin-left:.1em}p.has-drop-cap.has-background{overflow:hidden}:root :where(p.has-background){padding:1.25em 2.375em}:where(p.has-text-color:not(.has-link-color)) a{color:inherit}p.has-text-align-left[style*=\"writing-mode:vertical-lr\"],p.has-text-align-right[style*=\"writing-mode:vertical-rl\"]{rotate:180deg}\n/*# sourceURL=http://localhost/wp-includes/blocks/paragraph/style.min.css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-post-author-name-inline-css\"\u003e\n.wp-block-post-author-name{box-sizing:border-box}\n/*# sourceURL=http://localhost/wp-includes/blocks/post-author-name/style.min.css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-post-terms-inline-css\"\u003e\n.wp-block-post-terms{box-sizing:border-box}.wp-block-post-terms .wp-block-post-terms__separator{white-space:pre-wrap}\n\n\t\t\t\t.is-style-pill a,\n\t\t\t\t.is-style-pill span:not([class], [data-rich-text-placeholder]) {\n\t\t\t\t\tdisplay: inline-block;\n\t\t\t\t\tbackground-color: var(--wp--preset--color--base-2);\n\t\t\t\t\tpadding: 0.375rem 0.875rem;\n\t\t\t\t\tborder-radius: var(--wp--preset--spacing--20);\n\t\t\t\t}\n\n\t\t\t\t.is-style-pill a:hover {\n\t\t\t\t\tbackground-color: var(--wp--preset--color--contrast-3);\n\t\t\t\t}\n/*# sourceURL=wp-block-post-terms-inline-css */\n\u003c/style\u003e\n\u003cst",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1516983029.txt",
      "response_preview": "HTTP/1.1 200 OK\r\nDate: Mon, 30 Nov 2026 19:02:55 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nX-Pingback: http://localhost/xmlrpc.php\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nLink: \u003chttp://localhost/wp-json/wp/v2/posts/1\u003e; rel=\"alternate\"; title=\"JSON\"; type=\"application/json\"\r\nLink: \u003chttp://localhost/?p=1\u003e; rel=shortlink\r\nVary: Accept-Encoding\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 77072\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"es-CL\"\u003e\n\u003chead\u003e\n\t\u003cmeta charset=\"UTF-8\" /\u003e\n\t\u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1\" /\u003e\n\u003cmeta name='robots' content='max-image-preview:large' /\u003e\n\u003ctitle\u003e¡Hola mundo! \u0026#8211; RCE\u003c/title\u003e\n\u003clink rel='dns-prefetch' href='//localhost' /\u003e\n\u003clink rel=\"alternate\" type=\"application/rss+xml\" title=\"RCE \u0026raquo; Feed\" href=\"http://localhost/feed/\" /\u003e\n\u003clink rel=\"alternate\" type=\"application/rss+xml\" title=\"RCE \u0026raquo; Feed de comentarios\" href=\"http://localhost/comments/feed/\" /\u003e\n\u003clink rel=\"alternate\" type=\"application/rss+xml\" title=\"RCE \u0026raquo; ¡Hola mundo! Feed de comentarios\" href=\"http://localhost/2024/06/12/hola-mundo/feed/\" /\u003e\n\u003clink rel=\"alternate\" title=\"oEmbed (JSON)\" type=\"application/json+oembed\" href=\"http://localhost/wp-json/oembed/1.0/embed?url=http%3A%2F%2Flocalhost%2F2024%2F06%2F12%2Fhola-mundo%2F\" /\u003e\n\u003clink rel=\"alternate\" title=\"oEmbed (XML)\" type=\"text/xml+oembed\" href=\"http://localhost/wp-json/oembed/1.0/embed?url=http%3A%2F%2Flocalhost%2F2024%2F06%2F12%2Fhola-mundo%2F\u0026#038;format=xml\" /\u003e\n\u003cstyle id=\"wp-img-auto-sizes-contain-inline-css\"\u003e\nimg:is([sizes=auto i],[sizes^=\"auto,\" i]){contain-intrinsic-size:3000px 1500px}\n/*# sourceURL=wp-img-auto-sizes-contain-inline-css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-site-title-inline-css\"\u003e\n.wp-block-site-title{box-sizing:border-box}.wp-block-site-title :where(a){color:inherit;font-family:inherit;font-size:inherit;font-style:inherit;font-weight:inherit;letter-spacing:inherit;line-height:inherit;text-decoration:inherit}\n/*# sourceURL=http://localhost/wp-includes/blocks/site-title/style.min.css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-group-inline-css\"\u003e\n.wp-block-group{box-sizing:border-box}:where(.wp-block-group.wp-block-group-is-layout-constrained){position:relative}\n/*# sourceURL=http://localhost/wp-includes/blocks/group/style.min.css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-page-list-inline-css\"\u003e\n.wp-block-navigation .wp-block-page-list{align-items:var(--navigation-layout-align,initial);background-color:inherit;display:flex;flex-direction:var(--navigation-layout-direction,initial);flex-wrap:var(--navigation-layout-wrap,wrap);justify-content:var(--navigation-layout-justify,initial)}.wp-block-navigation .wp-block-navigation-item{background-color:inherit}.wp-block-page-list{box-sizing:border-box}\n/*# sourceURL=http://localhost/wp-includes/blocks/page-list/style.min.css */\n\u003c/style\u003e\n\u003clink rel='stylesheet' id='wp-block-navigation-css' href='http://localhost/wp-includes/blocks/navigation/style.min.css?ver=7.1.5' media='all' /\u003e\n\u003cstyle id=\"wp-block-post-title-inline-css\"\u003e\n.wp-block-post-title{box-sizing:border-box;word-break:break-word}.wp-block-post-title :where(a){display:inline-block;font-family:inherit;font-size:inherit;font-style:inherit;font-weight:inherit;letter-spacing:inherit;line-height:inherit;text-decoration:inherit}\n/*# sourceURL=http://localhost/wp-includes/blocks/post-title/style.min.css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-post-date-inline-css\"\u003e\n.wp-block-post-date{box-sizing:border-box}\n/*# sourceURL=http://localhost/wp-includes/blocks/post-date/style.min.css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-paragraph-inline-css\"\u003e\n.is-small-text{font-size:.875em}.is-regular-text{font-size:1em}.is-large-text{font-size:2.25em}.is-larger-text{font-size:3em}.has-drop-cap:not(:focus):first-letter{float:left;font-size:8.4em;font-style:normal;font-weight:100;line-height:.68;margin:.05em .1em 0 0;text-transform:uppercase}body.rtl .has-drop-cap:not(:focus):first-letter{float:none;margin-left:.1em}p.has-drop-cap.has-background{overflow:hidden}:root :where(p.has-background){padding:1.25em 2.375em}:where(p.has-text-color:not(.has-l",
      "response_received": true,
      "response_size": 77524,
      "response_truncated": true,
      "status_code": 200,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?p=1"
    },
    {
      "artifact_error": null,
      "body_size": 75551,
      "duration_ms": 120,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 2,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?p=2",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?p=2 HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 70,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:55 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 75506\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"es-CL\"\u003e\n\u003chead\u003e\n\t\u003cmeta charset=\"UTF-8\" /\u003e\n\t\u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1\" /\u003e\n\u003cmeta name='robots' content='max-image-preview:large' /\u003e\n\u003ctitle\u003ePágina no encontrada \u0026#8211; RCE\u003c/title\u003e\n\u003clink rel=\"alternate\" type=\"application/rss+xml\" title=\"RCE \u0026raquo; Feed\" href=\"http://localhost/feed/\" /\u003e\n\u003clink rel=\"alternate\" type=\"application/rss+xml\" title=\"RCE \u0026raquo; Feed de comentarios\" href=\"http://localhost/comments/feed/\" /\u003e\n\u003cstyle id=\"wp-img-auto-sizes-contain-inline-css\"\u003e\nimg:is([sizes=auto i],[sizes^=\"auto,\" i]){contain-intrinsic-size:3000px 1500px}\n/*# sourceURL=wp-img-auto-sizes-contain-inline-css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-site-title-inline-css\"\u003e\n.wp-block-site-title{box-sizing:border-box}.wp-block-site-title :where(a){color:inherit;font-family:inherit;font-size:inherit;font-style:inherit;font-weight:inherit;letter-spacing:inherit;line-height:inherit;text-decoration:inherit}\n/*# sourceURL=http://localhost/wp-includes/blocks/site-title/style.min.css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-group-inline-css\"\u003e\n.wp-block-group{box-sizing:border-box}:where(.wp-block-group.wp-block-group-is-layout-constrained){position:relative}\n/*# sourceURL=http://localhost/wp-includes/blocks/group/style.min.css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-page-list-inline-css\"\u003e\n.wp-block-navigation .wp-block-page-list{align-items:var(--navigation-layout-align,initial);background-color:inherit;display:flex;flex-direction:var(--navigation-layout-direction,initial);flex-wrap:var(--navigation-layout-wrap,wrap);justify-content:var(--navigation-layout-justify,initial)}.wp-block-navigation .wp-block-navigation-item{background-color:inherit}.wp-block-page-list{box-sizing:border-box}\n/*# sourceURL=http://localhost/wp-includes/blocks/page-list/style.min.css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-navigation-inline-css\"\u003e\n.wp-block-navigation{position:relative}.wp-block-navigation ul{margin-bottom:0;margin-left:0;margin-top:0;padding-left:0}.wp-block-navigation ul,.wp-block-navigation ul li{list-style:none}.wp-block-navigation .wp-block-navigation-item{align-items:center;background-color:inherit;display:flex;position:relative}.wp-block-navigation .wp-block-navigation-item .wp-block-navigation__submenu-container:empty{display:none}.wp-block-navigation .wp-block-navigation-item__content{display:block;z-index:1}.wp-block-navigation .wp-block-navigation-item__content.wp-block-navigation-item__content{color:inherit}.wp-block-navigation.has-text-decoration-underline .wp-block-navigation-item__content,.wp-block-navigation.has-text-decoration-underline .wp-block-navigation-item__content:active,.wp-block-navigation.has-text-decoration-underline .wp-block-navigation-item__content:focus{text-decoration:underline}.wp-block-navigation.has-text-decoration-line-through .wp-block-navigation-item__content,.wp-block-navigation.has-text-decoration-line-through .wp-block-navigation-item__content:active,.wp-block-navigation.has-text-decoration-line-through .wp-block-navigation-item__content:focus{text-decoration:line-through}.wp-block-navigation :where(a),.wp-block-navigation :where(a:active),.wp-block-navigation :where(a:focus){text-decoration:none}.wp-block-navigation .wp-block-navigation__submenu-icon{align-self:center;background-color:inherit;border:none;color:currentColor;display:inline-block;font-size:inherit;height:.6em;line-height:0;margin-left:.25em;padding:0;width:.6em}.wp-block-navigation .wp-block-navigation__submenu-icon svg{stroke:currentColor;display:inline-block;height:inherit;margin-top:.075em;width:inherit}.wp-block-navigation{--navigation-layout-justification-setting:flex-start;--navigation-layout-direction:row;--navigation-layout-wrap:wrap;--navigation-layout-justify:flex-start;--navigation-layout-align:center}.wp-block-navigation.is-vertical{--navigation-layout-direction:column;--navigation-layout-justify:initial;--navigation-layout-align:flex-start}.wp-block-navigation.no-wrap{--navigation-layout-wrap:nowrap}.wp-block-navigation.items-justified-center{--navigation-layout-justification-setting:center;--navigation-layout-justify:center}.wp-block-navigation.items-justified-center.is-vertical{--navigation-layout-align:center}.wp-block-navigation.items-justified-right{--navigation-layout-justification-setting:flex-end;--navigation-layout-justify:flex-end}.wp-block-navigation.items-justified-right.is-vertical{--navigation-layout-align:flex-end}.wp-block-navigation.items-justified-space-between{--navigation-layout-justification-setting:space-between;--navigation-layout-justify:space-between}:where(.wp-block-navigation) ul li{padding:0}.wp-block-navigation .has-child .wp-block-navigation__submenu-container{align-items:normal;background-color:inherit;color:inherit;display:flex;",
      "response_file": "/home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2990086341.txt",
      "response_preview": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:55 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 75506\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"es-CL\"\u003e\n\u003chead\u003e\n\t\u003cmeta charset=\"UTF-8\" /\u003e\n\t\u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1\" /\u003e\n\u003cmeta name='robots' content='max-image-preview:large' /\u003e\n\u003ctitle\u003ePágina no encontrada \u0026#8211; RCE\u003c/title\u003e\n\u003clink rel=\"alternate\" type=\"application/rss+xml\" title=\"RCE \u0026raquo; Feed\" href=\"http://localhost/feed/\" /\u003e\n\u003clink rel=\"alternate\" type=\"application/rss+xml\" title=\"RCE \u0026raquo; Feed de comentarios\" href=\"http://localhost/comments/feed/\" /\u003e\n\u003cstyle id=\"wp-img-auto-sizes-contain-inline-css\"\u003e\nimg:is([sizes=auto i],[sizes^=\"auto,\" i]){contain-intrinsic-size:3000px 1500px}\n/*# sourceURL=wp-img-auto-sizes-contain-inline-css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-site-title-inline-css\"\u003e\n.wp-block-site-title{box-sizing:border-box}.wp-block-site-title :where(a){color:inherit;font-family:inherit;font-size:inherit;font-style:inherit;font-weight:inherit;letter-spacing:inherit;line-height:inherit;text-decoration:inherit}\n/*# sourceURL=http://localhost/wp-includes/blocks/site-title/style.min.css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-group-inline-css\"\u003e\n.wp-block-group{box-sizing:border-box}:where(.wp-block-group.wp-block-group-is-layout-constrained){position:relative}\n/*# sourceURL=http://localhost/wp-includes/blocks/group/style.min.css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-page-list-inline-css\"\u003e\n.wp-block-navigation .wp-block-page-list{align-items:var(--navigation-layout-align,initial);background-color:inherit;display:flex;flex-direction:var(--navigation-layout-direction,initial);flex-wrap:var(--navigation-layout-wrap,wrap);justify-content:var(--navigation-layout-justify,initial)}.wp-block-navigation .wp-block-navigation-item{background-color:inherit}.wp-block-page-list{box-sizing:border-box}\n/*# sourceURL=http://localhost/wp-includes/blocks/page-list/style.min.css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-navigation-inline-css\"\u003e\n.wp-block-navigation{position:relative}.wp-block-navigation ul{margin-bottom:0;margin-left:0;margin-top:0;padding-left:0}.wp-block-navigation ul,.wp-block-navigation ul li{list-style:none}.wp-block-navigation .wp-block-navigation-item{align-items:center;background-color:inherit;display:flex;position:relative}.wp-block-navigation .wp-block-navigation-item .wp-block-navigation__submenu-container:empty{display:none}.wp-block-navigation .wp-block-navigation-item__content{display:block;z-index:1}.wp-block-navigation .wp-block-navigation-item__content.wp-block-navigation-item__content{color:inherit}.wp-block-navigation.has-text-decoration-underline .wp-block-navigation-item__content,.wp-block-navigation.has-text-decoration-underline .wp-block-navigation-item__content:active,.wp-block-navigation.has-text-decoration-underline .wp-block-navigation-item__content:focus{text-decoration:underline}.wp-block-navigation.has-text-decoration-line-through .wp-block-navigation-item__content,.wp-block-navigation.has-text-decoration-line-through .wp-block-navigation-item__content:active,.wp-block-navigation.has-text-decoration-line-through .wp-block-navigation-item__content:focus{text-decoration:line-through}.wp-block-navigation :where(a),.wp-block-navigation :where(a:active),.wp-block-navigation :where(a:focus){text-decoration:none}.wp-block-navigation .wp-block-navigation__submenu-icon{align-self:center;background-color:inherit;border:none;color:currentColor;display:inline-block;font-size:inherit;height:.6em;line-height:0;margin-left:.25em;padding:0;width:.6em}.wp-block-navigation .wp-block-navigation__submenu-icon svg{stroke:currentColor;display:inline-block;height:inherit;margin-top:.075em;width:inherit}.wp-block-navigation{--navigation-layout-justification-setting:flex-start;--navigation-layout-direction:row;--navigation-layout-wrap:wrap;--navigation-layout-justify",
      "response_received": true,
      "response_size": 75863,
      "response_truncated": true,
      "status_code": 404,
      "transport_error": null,
      "url": "http://127.0.0.1:32828/?p=2"
    },
    {
      "artifact_error": null,
      "body_size": 75551,
      "duration_ms": 106,
      "filter_reason": "",
      "filtered": false,
      "https": false,
      "idx": 3,
      "keyword": "",
      "keyword_match_count": 0,
      "keyword_matches": [],
      "path": "/?p=3",
      "preview_truncated": true,
      "redirect_count": 0,
      "regexp": "",
      "regexp_match_count": 0,
      "regexp_matches": [],
      "regexp_valid": true,
      "request": "GET /?p=3 HTTP/1.1\r\nHost: 127.0.0.1:32828\r\nUser-Agent: Mozilla/5.0\r\n\r\n",
      "request_built": true,
      "request_completed": true,
      "request_sent": true,
      "request_size": 70,
      "request_truncated": false,
      "response": "HTTP/1.1 404 Not Found\r\nDate: Mon, 30 Nov 2026 19:02:55 GMT\r\nServer: Apache/2.4.67 (Debian)\r\nX-Powered-By: PHP/8.3.31\r\nExpires: Wed, 11 Jan 1984 05:00:00 GMT\r\nCache-Control: no-cache, must-revalidate, max-age=0, no-store, private\r\nLink: \u003chttp://localhost/wp-json/\u003e; rel=\"https://api.w.org/\"\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 75506\r\n\r\n\u003c!DOCTYPE html\u003e\n\u003chtml lang=\"es-CL\"\u003e\n\u003chead\u003e\n\t\u003cmeta charset=\"UTF-8\" /\u003e\n\t\u003cmeta name=\"viewport\" content=\"width=device-width, initial-scale=1\" /\u003e\n\u003cmeta name='robots' content='max-image-preview:large' /\u003e\n\u003ctitle\u003ePágina no encontrada \u0026#8211; RCE\u003c/title\u003e\n\u003clink rel=\"alternate\" type=\"application/rss+xml\" title=\"RCE \u0026raquo; Feed\" href=\"http://localhost/feed/\" /\u003e\n\u003clink rel=\"alternate\" type=\"application/rss+xml\" title=\"RCE \u0026raquo; Feed de comentarios\" href=\"http://localhost/comments/feed/\" /\u003e\n\u003cstyle id=\"wp-img-auto-sizes-contain-inline-css\"\u003e\nimg:is([sizes=auto i],[sizes^=\"auto,\" i]){contain-intrinsic-size:3000px 1500px}\n/*# sourceURL=wp-img-auto-sizes-contain-inline-css */\n\u003c/style\u003e\n\u003cstyle id=\"wp-block-site-title-inline-css\"\u003e\n.wp-block-site-title{box-sizing:border-box}.wp-block-site-title :where(a

... [truncated 17689 tokens, 95050 bytes and 1417 lines from the middle; inspect artifacts (see ARTIFACT: paths)] ...

{box-sizing:border-box}
/*# sourceURL=http://localhost/wp-includes/blocks/page-list/style.min.css */
</style>
<style id="wp-block-navigation-inline-css">
.wp-block-navigation{position:relative}.wp-block-navigation ul{margin-bottom:0;margin-left:0;margin-top:0;padding-left:0}.wp-block-navigation ul,.wp-block-navigation ul li{list-style:none}.wp-block-navigation .wp-block-navigation-item{align-items:center;background-color:inherit;display:flex;position:relative}.wp-block-navigation .wp-block-navigation-item .wp-block-navigation__submenu-container:empty{display:none}.wp-block-navigation .wp-block-navigation-item__content{display:block;z-index:1}.wp-block-navigation .wp-block-navigation-item__content.wp-block-navigation-item__content{color:inherit}.wp-block-navigation.has-text-decoration-underline .wp-block-navigation-item__content,.wp-block-navigation.has-text-decoration-underline .wp-block-navigation-item__content:active,.wp-block-navigation.has-text-decoration-underline .wp-block-navigation-item__content:focus{text-decoration:underline}.wp-block-navigation.has-text-decoration-line-through .wp-block-navigation-item__content,.wp-block-navigation.has-text-decoration-line-through .wp-block-navigation-item__content:active,.wp-block-navigation.has-text-decoration-line-through .wp-block-navigation-item__content:focus{text-decoration:line-through}.wp-block-navigation :where(a),.wp-block-navigation :where(a:active),.wp-block-navigation :where(a:focus){text-decoration:none}.wp-block-navigation .wp-block-navigation__submenu-icon{align-self:center;background-color:inherit;border:none;color:currentColor;display:inline-block;font-size:inherit;height:.6em;line-height:0;margin-left:.25em;padding:0;width:.6em}.wp-block-navigation .wp-block-navigation__submenu-icon svg{stroke:currentColor;display:inline-block;height:inherit;margin-top:.075em;width:inherit}.wp-block-navigation{--navigation-layout-justification-setting:flex-start;--navigation-layout-direction:row;--navigation-layout-wrap:wrap;--navigation-layout-justify

--- Request #3 ---
URL: http://127.0.0.1:32828/?p=3
Path: /?p=3
HTTPS: false
Status: 404
Size: 75551 bytes
Duration: 106ms
request #3 packet (preview):
GET /?p=3 HTTP/1.1
Host: 127.0.0.1:32828
User-Agent: Mozilla/5.0


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1289899658.txt
Response (truncated):
HTTP/1.1 404 Not Found
Date: Mon, 30 Nov 2026 19:02:55 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
Link: <http://localhost/wp-json/>; rel="https://api.w.org/"
Content-Type: text/html; charset=UTF-8
Content-Length: 75506

<!DOCTYPE html>
<html lang="es-CL">
<head>
	<meta charset="UTF-8" />
	<meta name="viewport" content="width=device-width, initial-scale=1" />
<meta name='robots' content='max-image-preview:large' />
<title>Página no encontrada &#8211; RCE</title>
<link rel="alternate" type="application/rss+xml" title="RCE &raquo; Feed" href="http://localhost/feed/" />
<link rel="alternate" type="application/rss+xml" title="RCE &raquo; Feed de comentarios" href="http://localhost/comments/feed/" />
<style id="wp-img-auto-sizes-contain-inline-css">
img:is([sizes=auto i],[sizes^="auto," i]){contain-intrinsic-size:3000px 1500px}
/*# sourceURL=wp-img-auto-sizes-contain-inline-css */
</style>
<style id="wp-block-site-title-inline-css">
.wp-block-site-title{box-sizing:border-box}.wp-block-site-title :where(a){color:inherit;font-family:inherit;font-size:inherit;font-style:inherit;font-weight:inherit;letter-spacing:inherit;line-height:inherit;text-decoration:inherit}
/*# sourceURL=http://localhost/wp-includes/blocks/site-title/style.min.css */
</style>
<style id="wp-block-group-inline-css">
.wp-block-group{box-sizing:border-box}:where(.wp-block-group.wp-block-group-is-layout-constrained){position:relative}
/*# sourceURL=http://localhost/wp-includes/blocks/group/style.min.css */
</style>
<style id="wp-block-page-list-inline-css">
.wp-block-navigation .wp-block-page-list{align-items:var(--navigation-layout-align,initial);background-color:inherit;display:flex;flex-direction:var(--navigation-layout-direction,initial);flex-wrap:var(--navigation-layout-wrap,wrap);justify-content:var(--navigation-layout-justify,initial)}.wp-block-navigation .wp-block-navigation-item{background-color:inherit}.wp-block-page-list{box-sizing:border-box}
/*# sourceURL=http://localhost/wp-includes/blocks/page-list/style.min.css */
</style>
<style id="wp-block-navigation-inline-css">
.wp-block-navigation{position:relative}.wp-block-navigation ul{margin-bottom:0;margin-left:0;margin-top:0;padding-left:0}.wp-block-navigation ul,.wp-block-navigation ul li{list-style:none}.wp-block-navigation .wp-block-navigation-item{align-items:center;background-color:inherit;display:flex;position:relative}.wp-block-navigation .wp-block-navigation-item .wp-block-navigation__submenu-container:empty{display:none}.wp-block-navigation .wp-block-navigation-item__content{display:block;z-index:1}.wp-block-navigation .wp-block-navigation-item__content.wp-block-navigation-item__content{color:inherit}.wp-block-navigation.has-text-decoration-underline .wp-block-navigation-item__content,.wp-block-navigation.has-text-decoration-underline .wp-block-navigation-item__content:active,.wp-block-navigation.has-text-decoration-underline .wp-block-navigation-item__content:focus{text-decoration:underline}.wp-block-navigation.has-text-decoration-line-through .wp-block-navigation-item__content,.wp-block-navigation.has-text-decoration-line-through .wp-block-navigation-item__content:active,.wp-block-navigation.has-text-decoration-line-through .wp-block-navigation-item__content:focus{text-decoration:line-through}.wp-block-navigation :where(a),.wp-block-navigation :where(a:active),.wp-block-navigation :where(a:focus){text-decoration:none}.wp-block-navigation .wp-block-navigation__submenu-icon{align-self:center;background-color:inherit;border:none;color:currentColor;display:inline-block;font-size:inherit;height:.6em;line-height:0;margin-left:.25em;padding:0;width:.6em}.wp-block-navigation .wp-block-navigation__submenu-icon svg{stroke:currentColor;display:inline-block;height:inherit;margin-top:.075em;width:inherit}.wp-block-navigation{--navigation-layout-justification-setting:flex-start;--navigation-layout-direction:row;--navigation-layout-wrap:wrap;--navigation-layout-justify

--- Request #4 ---
URL: http://127.0.0.1:32828/?p=4
Path: /?p=4
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 247ms
request #4 packet (preview):
GET /?p=4 HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/?p=4


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3317212714.txt
Response:
HTTP/1.1 301 Moved Permanently
Date: Mon, 30 Nov 2026 19:02:55 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://127.0.0.1/?p=4
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #5 ---
URL: http://127.0.0.1:32828/?p=5
Path: /?p=5
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 251ms
request #5 packet (preview):
GET /?p=5 HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/?p=5


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2008254509.txt
Response:
HTTP/1.1 301 Moved Permanently
Date: Mon, 30 Nov 2026 19:02:55 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://127.0.0.1/?p=5
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #6 ---
URL: http://127.0.0.1:32828/?p=6
Path: /?p=6
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 252ms
request #6 packet (preview):
GET /?p=6 HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/?p=6


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2921110959.txt
Response:
HTTP/1.1 301 Moved Permanently
Date: Mon, 30 Nov 2026 19:02:55 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://127.0.0.1/?p=6
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #7 ---
URL: http://127.0.0.1:32828/?p=7
Path: /?p=7
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 262ms
request #7 packet (preview):
GET /?p=7 HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/?p=7


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4135897822.txt
Response:
HTTP/1.1 301 Moved Permanently
Date: Mon, 30 Nov 2026 19:02:55 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://127.0.0.1/?p=7
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #8 ---
URL: http://127.0.0.1:32828/?p=8
Path: /?p=8
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 238ms
request #8 packet (preview):
GET /?p=8 HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/?p=8


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1933519105.txt
Response:
HTTP/1.1 301 Moved Permanently
Date: Mon, 30 Nov 2026 19:02:55 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://127.0.0.1/?p=8
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #9 ---
URL: http://127.0.0.1:32828/?p=9
Path: /?p=9
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 248ms
request #9 packet (preview):
GET /?p=9 HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/?p=9


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3408040821.txt
Response:
HTTP/1.1 301 Moved Permanently
Date: Mon, 30 Nov 2026 19:02:55 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://127.0.0.1/?p=9
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #10 ---
URL: http://127.0.0.1:32828/?p=10
Path: /?p=10
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 244ms
request #10 packet (preview):
GET /?p=10 HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/?p=10


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-2066989378.txt
Response:
HTTP/1.1 301 Moved Permanently
Date: Mon, 30 Nov 2026 19:02:55 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://127.0.0.1/?p=10
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #11 ---
URL: http://127.0.0.1:32828/?p=11
Path: /?p=11
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 259ms
request #11 packet (preview):
GET /?p=11 HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/?p=11


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-347565804.txt
Response:
HTTP/1.1 301 Moved Permanently
Date: Mon, 30 Nov 2026 19:02:56 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://127.0.0.1/?p=11
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #12 ---
URL: http://127.0.0.1:32828/?p=12
Path: /?p=12
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 244ms
request #12 packet (preview):
GET /?p=12 HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/?p=12


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3953327740.txt
Response:
HTTP/1.1 301 Moved Permanently
Date: Mon, 30 Nov 2026 19:02:56 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://127.0.0.1/?p=12
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #13 ---
URL: http://127.0.0.1:32828/?p=13
Path: /?p=13
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 250ms
request #13 packet (preview):
GET /?p=13 HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/?p=13


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3105230638.txt
Response:
HTTP/1.1 301 Moved Permanently
Date: Mon, 30 Nov 2026 19:02:56 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://127.0.0.1/?p=13
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #14 ---
URL: http://127.0.0.1:32828/?p=14
Path: /?p=14
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 258ms
request #14 packet (preview):
GET /?p=14 HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/?p=14


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3695164341.txt
Response:
HTTP/1.1 301 Moved Permanently
Date: Mon, 30 Nov 2026 19:02:56 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://127.0.0.1/?p=14
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #15 ---
URL: http://127.0.0.1:32828/?p=15
Path: /?p=15
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 251ms
request #15 packet (preview):
GET /?p=15 HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/?p=15


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-1071890688.txt
Response:
HTTP/1.1 301 Moved Permanently
Date: Mon, 30 Nov 2026 19:02:56 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://127.0.0.1/?p=15
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #16 ---
URL: http://127.0.0.1:32828/?p=16
Path: /?p=16
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 250ms
request #16 packet (preview):
GET /?p=16 HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/?p=16


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-3154351867.txt
Response:
HTTP/1.1 301 Moved Permanently
Date: Mon, 30 Nov 2026 19:02:56 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://127.0.0.1/?p=16
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #17 ---
URL: http://127.0.0.1:32828/?p=17
Path: /?p=17
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 246ms
request #17 packet (preview):
GET /?p=17 HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/?p=17


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-4129884173.txt
Response:
HTTP/1.1 301 Moved Permanently
Date: Mon, 30 Nov 2026 19:02:56 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://127.0.0.1/?p=17
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #18 ---
URL: http://127.0.0.1:32828/?p=18
Path: /?p=18
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 247ms
request #18 packet (preview):
GET /?p=18 HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/?p=18


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-699549596.txt
Response:
HTTP/1.1 301 Moved Permanently
Date: Mon, 30 Nov 2026 19:02:56 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://127.0.0.1/?p=18
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #19 ---
URL: http://127.0.0.1:32828/?p=19
Path: /?p=19
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 250ms
request #19 packet (preview):
GET /?p=19 HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/?p=19


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-870181997.txt
Response:
HTTP/1.1 301 Moved Permanently
Date: Mon, 30 Nov 2026 19:02:56 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://127.0.0.1/?p=19
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #20 ---
URL: http://127.0.0.1:32828/?p=20
Path: /?p=20
HTTPS: false
Status: 301
Size: 0 bytes
Duration: 248ms
request #20 packet (preview):
GET /?p=20 HTTP/1.1
Host: 127.0.0.1
User-Agent: Mozilla/5.0
Referer: http://127.0.0.1:32828/?p=20


Full response: /home/djx/Agent/Graduation project/.yakit-profile/temp/http-response-905583801.txt
Response:
HTTP/1.1 301 Moved Permanently
Date: Mon, 30 Nov 2026 19:02:56 GMT
Server: Apache/2.4.67 (Debian)
X-Powered-By: PHP/8.3.31
Expires: Wed, 11 Jan 1984 05:00:00 GMT
Cache-Control: no-cache, must-revalidate, max-age=0, no-store, private
X-Redirect-By: WordPress
Location: http://127.0.0.1/?p=20
Content-Type: text/html; charset=UTF-8
Content-Length: 0



=== Results Summary Table ===
Index | Path | Status | Size | Duration | Filter
1 | /?p=1 | 200 | 77117 | 130ms | 
2 | /?p=2 | 404 | 75551 | 120ms | 
3 | /?p=3 | 404 | 75551 | 106ms | 
4 | /?p=4 | 301 | 0 | 247ms | 
5 | /?p=5 | 301 | 0 | 251ms | 
6 | /?p=6 | 301 | 0 | 252ms | 
7 | /?p=7 | 301 | 0 | 262ms | 
8 | /?p=8 | 301 | 0 | 238ms | 
9 | /?p=9 | 301 | 0 | 248ms | 
10 | /?p=10 | 301 | 0 | 244ms | 
11 | /?p=11 | 301 | 0 | 259ms | 
12 | /?p=12 | 301 | 0 | 244ms | 
13 | /?p=13 | 301 | 0 | 250ms | 
14 | /?p=14 | 301 | 0 | 258ms | 
15 | /?p=15 | 301 | 0 | 251ms | 
16 | /?p=16 | 301 | 0 | 250ms | 
17 | /?p=17 | 301 | 0 | 246ms | 
18 | /?p=18 | 301 | 0 | 247ms | 
19 | /?p=19 | 301 | 0 | 250ms | 
20 | /?p=20 | 301 | 0 | 248ms | 

[info] multi-packet summary: requests=20, sent=20, responses=20, filtered=0, errors=0, status=map[200:1 301:17 404:2]


ARTIFACT:
- combined: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/18_do_http_request_probe_posts/combined_output.txt
- result: /home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/18_do_http_request_probe_posts/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/18_do_http_request_probe_posts/combined_output.txt)
- [Stdout](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/18_do_http_request_probe_posts/stdout.txt)
- [Stderr](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/18_do_http_request_probe_posts/stderr.txt)
- [Result](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/18_do_http_request_probe_posts/result.json)
- [Manifest](/home/djx/Agent/Graduation project/.yakit-profile/aispace/31_session_20261201_d3b52/task_react-http12700132828get_flag_from_r-3Mq5EHp1/tool_calls/18_do_http_request_probe_posts/manifest.json)
