# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-1
- **Identifier**: fetch_contact_page_plugins
- **Call ID**: 3EMlbhITpOfkT1PPfbEBwglRvmj

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
method: GET
redirect-times: 3
regexp-match: /wp-content/plugins/([^/"'?]+)|ver=([\d.]+)|wpcf7|contact-form-7|Stable tag
show-request: "no"
timeout: 10
url: http://127.0.0.1:32799/index.php/contact/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET http://127.0.0.1:32799/index.php/contact/)
[info] request packet (188 bytes):
GET /index.php/contact/ HTTP/1.1
Host: 127.0.0.1:32799
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 127.0.0.1:32799 is open
[info] dns: 153ns, connect: 151.12µs, server: 45.40105ms, total: 70.288223ms
[info] response: HTTP/1.1 200 OK (body size: 163090)
[info] response packet [size:163464] saved to /home/djx/yakit-projects/temp/http-response-4227774287.txt
[info] response packet too large (163464 bytes), skip inline printing, see pattern match results below and saved file
[info] searching regexp pattern: /wp-content/plugins/([^/"'?]+)|ver=([\d.]+)|wpcf7|contact-form-7|Stable tag
[info] regexp match:
  26 | .wp-block-navigation .wp-block-navigation-item__label{overflow-wrap:break-word}.wp-block-navigation .wp-block-navigation-item__description{display:none}.link-ui-tools{outline:1px solid #f0f0f0;padding:8px}.link-ui-block-inserter{padding-top:8px}.link-ui-block-inserter__back{margin-left:8px;text-transform:uppercase}
  27 | /*# sourceURL=http://127.0.0.1:32799/wp-includes/blocks/navigation-link/style.min.css */
  28 | </style>
  29 > <link rel='stylesheet' id='wp-block-navigation-css' href='http://127.0.0.1:32799/wp-includes/blocks/navigation/style.min.css?ver=7.0' media='all' />
                                                                                                                                     ^~~~~~~~              
  30 | <style id="wp-block-group-inline-css">
  31 | .wp-block-group{box-sizing:border-box}:where(.wp-block-group.wp-block-group-is-layout-constrained){position:relative}
  32 | /*# sourceURL=http://127.0.0.1:32799/wp-includes/blocks/group/style.min.css */

[info] regexp match:
  51 | .wp-block-search .wp-block-search__label{font-weight:700}.wp-block-search__button{border:1px solid #ccc;padding:.375em .625em}
  52 | /*# sourceURL=http://127.0.0.1:32799/wp-includes/blocks/search/theme.min.css */
  53 | </style>
  54 > <link rel='stylesheet' id='rock-tune-header-search-style-css' href='http://127.0.0.1:32799/wp-content/themes/rock-tune/inc/blocks/dist/style-header-search.css?ver=1718671541' media='all' />
                                                                                                                                                                       ^~~~~~~~~~~~~~~              
  55 | <style id="wp-block-template-part-theme-inline-css">
  56 | :root :where(.wp-block-template-part.has-background){margin-bottom:0;margin-top:0;padding:1.25em 2.375em}
  57 | /*# sourceURL=http://127.0.0.1:32799/wp-includes/blocks/template-part/theme.min.css */

[info] regexp match:
  60 | .wp-block-post-title{box-sizing:border-box;word-break:break-word}.wp-block-post-title :where(a){display:inline-block;font-family:inherit;font-size:inherit;font-style:inherit;font-weight:inherit;letter-spacing:inherit;line-height:inherit;text-decoration:inherit}
  61 | /*# sourceURL=http://127.0.0.1:32799/wp-includes/blocks/post-title/style.min.css */
  62 | </style>
  63 > <link rel='stylesheet' id='wp-block-cover-css' href='http://127.0.0.1:32799/wp-includes/blocks/cover/style.min.css?ver=7.0' media='all' />
                                                                                                                           ^~~~~~~~              
  64 | <style id="wp-block-post-content-inline-css">
  65 | .wp-block-post-content{display:flow-root}
  66 | /*# sourceURL=http://127.0.0.1:32799/wp-includes/blocks/post-content/style.min.css */

[info] regexp match:
 131 | .skip-link.screen-reader-text{border:0;clip-path:inset(50%);height:1px;margin:-1px;overflow:hidden;padding:0;position:absolute!important;width:1px;word-wrap:normal!important;word-break:normal!important}.skip-link.screen-reader-text:focus{background-color:#eee;clip-path:none;color:#444;display:block;font-size:1em;height:auto;left:5px;line-height:normal;padding:15px 23px 14px;text-decoration:none;top:5px;width:auto;z-index:100000}
 132 | /*# sourceURL=/wp-includes/css/wp-block-template-skip-link.min.css */
 133 | </style>
 134 > <link rel='stylesheet' id='rock-tune-style-css' href='http://127.0.0.1:32799/wp-content/themes/rock-tune/style.css?ver=1718671541' media='all' />
                                                                                                                           ^~~~~~~~~~~~~~~              
 135 | <link rel="https://api.w.org/" href="http://127.0.0.1:32799/index.php/wp-json/" /><link rel="alternate" title="JSON" type="application/json" href="http://127.0.0.1:32799/index.php/wp-json/wp/v2/pages/22" /><link rel="EditURI" type="application/rsd+xml" title="RSD" href="http://127.0.0.1:32799/xmlrpc.php?rsd" />
 136 | <meta name="generator" content="WordPress 7.0" />
 137 | <link rel="canonical" href="http://127.0.0.1:32799/index.php/contact/" />

[info] regexp match:
 283 | <h2 class="wp-block-heading has-section-title-font-size">Let’s Talk</h2>
 284 | <p>To request a service or want to visit for a checkups, contact us directly or fill out a form we will get back to you promptly.</p>
 285 | </div>
 286 > <div class="wp-block-contact-form-7-contact-form-selector">
                             ^~~~~~~~~~~~~~~                      
 287 | <div class="wpcf7 js" id="wpcf7-f680-p95-o1" lang="en-US" dir="ltr">
 288 | <div class="screen-reader-response"><p role="status" aria-live="polite" aria-atomic="true"></p> <ul></ul></div>
 289 | <form action="/rock-tune/contact/#wpcf7-f680-p95-o1" method="post" class="wpcf7-form init" aria-label="Contact form" novalidate="novalidate" data-status="init">

[info] regexp match:
 284 | <p>To request a service or want to visit for a checkups, contact us directly or fill out a form we will get back to you promptly.</p>
 285 | </div>
 286 | <div class="wp-block-contact-form-7-contact-form-selector">
 287 > <div class="wpcf7 js" id="wpcf7-f680-p95-o1" lang="en-US" dir="ltr">
                    ^~~~~~                                                 
 288 | <div class="screen-reader-response"><p role="status" aria-live="polite" aria-atomic="true"></p> <ul></ul></div>
 289 | <form action="/rock-tune/contact/#wpcf7-f680-p95-o1" method="post" class="wpcf7-form init" aria-label="Contact form" novalidate="novalidate" data-status="init">
 290 | <div style="display: none;">

[info] regexp match:
 284 | <p>To request a service or want to visit for a checkups, contact us directly or fill out a form we will get back to you promptly.</p>
 285 | </div>
 286 | <div class="wp-block-contact-form-7-contact-form-selector">
 287 > <div class="wpcf7 js" id="wpcf7-f680-p95-o1" lang="en-US" dir="ltr">
                                  ^~~~~~                                   
 288 | <div class="screen-reader-response"><p role="status" aria-live="polite" aria-atomic="true"></p> <ul></ul></div>
 289 | <form action="/rock-tune/contact/#wpcf7-f680-p95-o1" method="post" class="wpcf7-form init" aria-label="Contact form" novalidate="novalidate" data-status="init">
 290 | <div style="display: none;">

[info] regexp match:
 286 | <div class="wp-block-contact-form-7-contact-form-selector">
 287 | <div class="wpcf7 js" id="wpcf7-f680-p95-o1" lang="en-US" dir="ltr">
 288 | <div class="screen-reader-response"><p role="status" aria-live="polite" aria-atomic="true"></p> <ul></ul></div>
 289 > <form action="/rock-tune/contact/#wpcf7-f680-p95-o1" method="post" class="wpcf7-form init" aria-label="Contact form" novalidate="novalidate" data-status="init">
                                          ^~~~~~                                                                                                                       
 290 | <div style="display: none;">
 291 | <input type="hidden" name="_wpcf7" value="680">
 292 | <input type="hidden" name="_wpcf7_version" value="5.9.5">

[info] regexp match:
 286 | <div class="wp-block-contact-form-7-contact-form-selector">
 287 | <div class="wpcf7 js" id="wpcf7-f680-p95-o1" lang="en-US" dir="ltr">
 288 | <div class="screen-reader-response"><p role="status" aria-live="polite" aria-atomic="true"></p> <ul></ul></div>
 289 > <form action="/rock-tune/contact/#wpcf7-f680-p95-o1" method="post" class="wpcf7-form init" aria-label="Contact form" novalidate="novalidate" data-status="init">
                                                                                  ^~~~~~                                                                               
 290 | <div style="display: none;">
 291 | <input type="hidden" name="_wpcf7" value="680">
 292 | <input type="hidden" name="_wpcf7_version" value="5.9.5">

[info] regexp match:
 288 | <div class="screen-reader-response"><p role="status" aria-live="polite" aria-atomic="true"></p> <ul></ul></div>
 289 | <form action="/rock-tune/contact/#wpcf7-f680-p95-o1" method="post" class="wpcf7-form init" aria-label="Contact form" novalidate="novalidate" data-status="init">
 290 | <div style="display: none;">
 291 > <input type="hidden" name="_wpcf7" value="680">
                                    ^~~~~~            
 292 | <input type="hidden" name="_wpcf7_version" value="5.9.5">
 293 | <input type="hidden" name="_wpcf7_locale" value="en_US">
 294 | <input type="hidden" name="_wpcf7_unit_tag" value="wpcf7-f680-p95-o1">

[info] regexp match:
 289 | <form action="/rock-tune/contact/#wpcf7-f680-p95-o1" method="post" class="wpcf7-form init" aria-label="Contact form" novalidate="novalidate" data-status="init">
 290 | <div style="display: none;">
 291 | <input type="hidden" name="_wpcf7" value="680">
 292 > <input type="hidden" name="_wpcf7_version" value="5.9.5">
                                    ^~~~~~                      
 293 | <input type="hidden" name="_wpcf7_locale" value="en_US">
 294 | <input type="hidden" name="_wpcf7_unit_tag" value="wpcf7-f680-p95-o1">
 295 | <input type="hidden" name="_wpcf7_container_post" value="95">

[info] regexp match:
 290 | <div style="display: none;">
 291 | <input type="hidden" name="_wpcf7" value="680">
 292 | <input type="hidden" name="_wpcf7_version" value="5.9.5">
 293 > <input type="hidden" name="_wpcf7_locale" value="en_US">
                                    ^~~~~~                     
 294 | <input type="hidden" name="_wpcf7_unit_tag" value="wpcf7-f680-p95-o1">
 295 | <input type="hidden" name="_wpcf7_container_post" value="95">
 296 | <input type="hidden" name="_wpcf7_posted_data_hash" value="">

[info] regexp match:
 291 | <input type="hidden" name="_wpcf7" value="680">
 292 | <input type="hidden" name="_wpcf7_version" value="5.9.5">
 293 | <input type="hidden" name="_wpcf7_locale" value="en_US">
 294 > <input type="hidden" name="_wpcf7_unit_tag" value="wpcf7-f680-p95-o1">
                                    ^~~~~~                                   
 295 | <input type="hidden" name="_wpcf7_container_post" value="95">
 296 | <input type="hidden" name="_wpcf7_posted_data_hash" value="">
 297 | </div>

[info] regexp match:
 291 | <input type="hidden" name="_wpcf7" value="680">
 292 | <input type="hidden" name="_wpcf7_version" value="5.9.5">
 293 | <input type="hidden" name="_wpcf7_locale" value="en_US">
 294 > <input type="hidden" name="_wpcf7_unit_tag" value="wpcf7-f680-p95-o1">
                                                           ^~~~~~            
 295 | <input type="hidden" name="_wpcf7_container_post" value="95">
 296 | <input type="hidden" name="_wpcf7_posted_data_hash" value="">
 297 | </div>

[info] regexp match:
 292 | <input type="hidden" name="_wpcf7_version" value="5.9.5">
 293 | <input type="hidden" name="_wpcf7_locale" value="en_US">
 294 | <input type="hidden" name="_wpcf7_unit_tag" value="wpcf7-f680-p95-o1">
 295 > <input type="hidden" name="_wpcf7_container_post" value="95">
                                    ^~~~~~                          
 296 | <input type="hidden" name="_wpcf7_posted_data_hash" value="">
 297 | </div>
 298 | <p><label> Your name<br>

[info] regexp match:
 293 | <input type="hidden" name="_wpcf7_locale" value="en_US">
 294 | <input type="hidden" name="_wpcf7_unit_tag" value="wpcf7-f680-p95-o1">
 295 | <input type="hidden" name="_wpcf7_container_post" value="95">
 296 > <input type="hidden" name="_wpcf7_posted_data_hash" value="">
                                    ^~~~~~                          
 297 | </div>
 298 | <p><label> Your name<br>
 299 | <span class="wpcf7-form-control-wrap" data-name="your-name"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-name"></span> </label>

[info] regexp match:
 296 | <input type="hidden" name="_wpcf7_posted_data_hash" value="">
 297 | </div>
 298 | <p><label> Your name<br>
 299 > <span class="wpcf7-form-control-wrap" data-name="your-name"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-name"></span> </label>
                     ^~~~~~                                                                                                                                                                                                                           
 300 | </p>
 301 | <p><label> Your email<br>
 302 | <span class="wpcf7-form-control-wrap" data-name="your-email"><input size="40" class="wpcf7-form-control wpcf7-email wpcf7-validates-as-required wpcf7-text wpcf7-validates-as-email" aria-required="true" aria-invalid="false" value="" type="email" name="your-email"></span> </label>

[info] regexp match:
 296 | <input type="hidden" name="_wpcf7_posted_data_hash" value="">
 297 | </div>
 298 | <p><label> Your name<br>
 299 > <span class="wpcf7-form-control-wrap" data-name="your-name"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-name"></span> </label>
                                                                                            ^~~~~~                                                                                                                                                    
 300 | </p>
 301 | <p><label> Your email<br>
 302 | <span class="wpcf7-form-control-wrap" data-name="your-email"><input size="40" class="wpcf7-form-control wpcf7-email wpcf7-validates-as-required wpcf7-text wpcf7-validates-as-email" aria-required="true" aria-invalid="false" value="" type="email" name="your-email"></span> </label>

[info] regexp match:
 296 | <input type="hidden" name="_wpcf7_posted_data_hash" value="">
 297 | </div>
 298 | <p><label> Your name<br>
 299 > <span class="wpcf7-form-control-wrap" data-name="your-name"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-name"></span> </label>
                                                                                                               ^~~~~~                                                                                                                                 
 300 | </p>
 301 | <p><label> Your email<br>
 302 | <span class="wpcf7-form-control-wrap" data-name="your-email"><input size="40" class="wpcf7-form-control wpcf7-email wpcf7-validates-as-required wpcf7-text wpcf7-validates-as-email" aria-required="true" aria-invalid="false" value="" type="email" name="your-email"></span> </label>

[info] regexp match:
 296 | <input type="hidden" name="_wpcf7_posted_data_hash" value="">
 297 | </div>
 298 | <p><label> Your name<br>
 299 > <span class="wpcf7-form-control-wrap" data-name="your-name"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-name"></span> </label>
                                                                                                                          ^~~~~~                                                                                                                      
 300 | </p>
 301 | <p><label> Your email<br>
 302 | <span class="wpcf7-form-control-wrap" data-name="your-email"><input size="40" class="wpcf7-form-control wpcf7-email wpcf7-validates-as-required wpcf7-text wpcf7-validates-as-email" aria-required="true" aria-invalid="false" value="" type="email" name="your-email"></span> </label>

[info] regexp match:
 299 | <span class="wpcf7-form-control-wrap" data-name="your-name"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-name"></span> </label>
 300 | </p>
 301 | <p><label> Your email<br>
 302 > <span class="wpcf7-form-control-wrap" data-name="your-email"><input size="40" class="wpcf7-form-control wpcf7-email wpcf7-validates-as-required wpcf7-text wpcf7-validates-as-email" aria-required="true" aria-invalid="false" value="" type="email" name="your-email"></span> </label>
                     ^~~~~~                                                                                                                                                                                                                                                                   
 303 | </p>
 304 | <p><label> Subject<br>
 305 | <span class="wpcf7-form-control-wrap" data-name="your-subject"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-subject"></span> </label>

[info] regexp match:
 299 | <span class="wpcf7-form-control-wrap" data-name="your-name"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-name"></span> </label>
 300 | </p>
 301 | <p><label> Your email<br>
 302 > <span class="wpcf7-form-control-wrap" data-name="your-email"><input size="40" class="wpcf7-form-control wpcf7-email wpcf7-validates-as-required wpcf7-text wpcf7-validates-as-email" aria-required="true" aria-invalid="false" value="" type="email" name="your-email"></span> </label>
                                                                                             ^~~~~~                                                                                                                                                                                           
 303 | </p>
 304 | <p><label> Subject<br>
 305 | <span class="wpcf7-form-control-wrap" data-name="your-subject"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-subject"></span> </label>

[info] regexp match:
 299 | <span class="wpcf7-form-control-wrap" data-name="your-name"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-name"></span> </label>
 300 | </p>
 301 | <p><label> Your email<br>
 302 > <span class="wpcf7-form-control-wrap" data-name="your-email"><input size="40" class="wpcf7-form-control wpcf7-email wpcf7-validates-as-required wpcf7-text wpcf7-validates-as-email" aria-required="true" aria-invalid="false" value="" type="email" name="your-email"></span> </label>
                                                                                                                ^~~~~~                                                                                                                                                                        
 303 | </p>
 304 | <p><label> Subject<br>
 305 | <span class="wpcf7-form-control-wrap" data-name="your-subject"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-subject"></span> </label>

[info] regexp match:
 299 | <span class="wpcf7-form-control-wrap" data-name="your-name"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-name"></span> </label>
 300 | </p>
 301 | <p><label> Your email<br>
 302 > <span class="wpcf7-form-control-wrap" data-name="your-email"><input size="40" class="wpcf7-form-control wpcf7-email wpcf7-validates-as-required wpcf7-text wpcf7-validates-as-email" aria-required="true" aria-invalid="false" value="" type="email" name="your-email"></span> </label>
                                                                                                                            ^~~~~~                                                                                                                                                            
 303 | </p>
 304 | <p><label> Subject<br>
 305 | <span class="wpcf7-form-control-wrap" data-name="your-subject"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-subject"></span> </label>

[info] regexp match:
 299 | <span class="wpcf7-form-control-wrap" data-name="your-name"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-name"></span> </label>
 300 | </p>
 301 | <p><label> Your email<br>
 302 > <span class="wpcf7-form-control-wrap" data-name="your-email"><input size="40" class="wpcf7-form-control wpcf7-email wpcf7-validates-as-required wpcf7-text wpcf7-validates-as-email" aria-required="true" aria-invalid="false" value="" type="email" name="your-email"></span> </label>
                                                                                                                                                        ^~~~~~                                                                                                                                
 303 | </p>
 304 | <p><label> Subject<br>
 305 | <span class="wpcf7-form-control-wrap" data-name="your-subject"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-subject"></span> </label>

[info] regexp match:
 299 | <span class="wpcf7-form-control-wrap" data-name="your-name"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-name"></span> </label>
 300 | </p>
 301 | <p><label> Your email<br>
 302 > <span class="wpcf7-form-control-wrap" data-name="your-email"><input size="40" class="wpcf7-form-control wpcf7-email wpcf7-validates-as-required wpcf7-text wpcf7-validates-as-email" aria-required="true" aria-invalid="false" value="" type="email" name="your-email"></span> </label>
                                                                                                                                                                   ^~~~~~                                                                                                                     
 303 | </p>
 304 | <p><label> Subject<br>
 305 | <span class="wpcf7-form-control-wrap" data-name="your-subject"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-subject"></span> </label>

[info] regexp match:
 302 | <span class="wpcf7-form-control-wrap" data-name="your-email"><input size="40" class="wpcf7-form-control wpcf7-email wpcf7-validates-as-required wpcf7-text wpcf7-validates-as-email" aria-required="true" aria-invalid="false" value="" type="email" name="your-email"></span> </label>
 303 | </p>
 304 | <p><label> Subject<br>
 305 > <span class="wpcf7-form-control-wrap" data-name="your-subject"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-subject"></span> </label>
                     ^~~~~~                                                                                                                                                                                                                                 
 306 | </p>
 307 | <p><label> Your message (optional)<br>
 308 | <span class="wpcf7-form-control-wrap" data-name="your-message"><textarea cols="40" rows="10" class="wpcf7-form-control wpcf7-textarea" aria-invalid="false" name="your-message"></textarea></span> </label>

[info] regexp match:
 302 | <span class="wpcf7-form-control-wrap" data-name="your-email"><input size="40" class="wpcf7-form-control wpcf7-email wpcf7-validates-as-required wpcf7-text wpcf7-validates-as-email" aria-required="true" aria-invalid="false" value="" type="email" name="your-email"></span> </label>
 303 | </p>
 304 | <p><label> Subject<br>
 305 > <span class="wpcf7-form-control-wrap" data-name="your-subject"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-subject"></span> </label>
                                                                                               ^~~~~~                                                                                                                                                       
 306 | </p>
 307 | <p><label> Your message (optional)<br>
 308 | <span class="wpcf7-form-control-wrap" data-name="your-message"><textarea cols="40" rows="10" class="wpcf7-form-control wpcf7-textarea" aria-invalid="false" name="your-message"></textarea></span> </label>

[info] regexp match:
 302 | <span class="wpcf7-form-control-wrap" data-name="your-email"><input size="40" class="wpcf7-form-control wpcf7-email wpcf7-validates-as-required wpcf7-text wpcf7-validates-as-email" aria-required="true" aria-invalid="false" value="" type="email" name="your-email"></span> </label>
 303 | </p>
 304 | <p><label> Subject<br>
 305 > <span class="wpcf7-form-control-wrap" data-name="your-subject"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-subject"></span> </label>
                                                                                                                  ^~~~~~                                                                                                                                    
 306 | </p>
 307 | <p><label> Your message (optional)<br>
 308 | <span class="wpcf7-form-control-wrap" data-name="your-message"><textarea cols="40" rows="10" class="wpcf7-form-control wpcf7-textarea" aria-invalid="false" name="your-message"></textarea></span> </label>

[info] regexp match:
 302 | <span class="wpcf7-form-control-wrap" data-name="your-email"><input size="40" class="wpcf7-form-control wpcf7-email wpcf7-validates-as-required wpcf7-text wpcf7-validates-as-email" aria-required="true" aria-invalid="false" value="" type="email" name="your-email"></span> </label>
 303 | </p>
 304 | <p><label> Subject<br>
 305 > <span class="wpcf7-form-control-wrap" data-name="your-subject"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-subject"></span> </label>
                                                                                                                             ^~~~~~                                                                                                                         
 306 | </p>
 307 | <p><label> Your message (optional)<br>
 308 | <span class="wpcf7-form-control-wrap" data-name="your-message"><textarea cols="40" rows="10" class="wpcf7-form-control wpcf7-textarea" aria-invalid="false" name="your-message"></textarea></span> </label>

[info] regexp match:
 305 | <span class="wpcf7-form-control-wrap" data-name="your-subject"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-subject"></span> </label>
 306 | </p>
 307 | <p><label> Your message (optional)<br>
 308 > <span class="wpcf7-form-control-wrap" data-name="your-message"><textarea cols="40" rows="10" class="wpcf7-form-control wpcf7-textarea" aria-invalid="false" name="your-message"></textarea></span> </label>
                     ^~~~~~                                                                                                                                                                                       
 309 | </p>
 310 | <p><input class="wpcf7-form-control wpcf7-submit has-spinner" type="submit" value="Submit"><span class="wpcf7-spinner"></span>
 311 | </p><div class="wpcf7-response-output" aria-hidden="true"></div>

[info] regexp match:
 305 | <span class="wpcf7-form-control-wrap" data-name="your-subject"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-subject"></span> </label>
 306 | </p>
 307 | <p><label> Your message (optional)<br>
 308 > <span class="wpcf7-form-control-wrap" data-name="your-message"><textarea cols="40" rows="10" class="wpcf7-form-control wpcf7-textarea" aria-invalid="false" name="your-message"></textarea></span> </label>
                                                                                                            ^~~~~~                                                                                                
 309 | </p>
 310 | <p><input class="wpcf7-form-control wpcf7-submit has-spinner" type="submit" value="Submit"><span class="wpcf7-spinner"></span>
 311 | </p><div class="wpcf7-response-output" aria-hidden="true"></div>

[info] regexp match:
 305 | <span class="wpcf7-form-control-wrap" data-name="your-subject"><input size="40" class="wpcf7-form-control wpcf7-text wpcf7-validates-as-required" aria-required="true" aria-invalid="false" value="" type="text" name="your-subject"></span> </label>
 306 | </p>
 307 | <p><label> Your message (optional)<br>
 308 > <span class="wpcf7-form-control-wrap" data-name="your-message"><textarea cols="40" rows="10" class="wpcf7-form-control wpcf7-textarea" aria-invalid="false" name="your-message"></textarea></span> </label>
                                                                                                                               ^~~~~~                                                                             
 309 | </p>
 310 | <p><input class="wpcf7-form-control wpcf7-submit has-spinner" type="submit" value="Submit"><span class="wpcf7-spinner"></span>
 311 | </p><div class="wpcf7-response-output" aria-hidden="true"></div>

[info] regexp match:
 307 | <p><label> Your message (optional)<br>
 308 | <span class="wpcf7-form-control-wrap" data-name="your-message"><textarea cols="40" rows="10" class="wpcf7-form-control wpcf7-textarea" aria-invalid="false" name="your-message"></textarea></span> </label>
 309 | </p>
 310 > <p><input class="wpcf7-form-control wpcf7-submit has-spinner" type="submit" value="Submit"><span class="wpcf7-spinner"></span>
                         ^~~~~~                                                                                                      
 311 | </p><div class="wpcf7-response-output" aria-hidden="true"></div>
 312 | </form>
 313 | </div>

[info] regexp match:
 307 | <p><label> Your message (optional)<br>
 308 | <span class="wpcf7-form-control-wrap" data-name="your-message"><textarea cols="40" rows="10" class="wpcf7-form-control wpcf7-textarea" aria-invalid="false" name="your-message"></textarea></span> </label>
 309 | </p>
 310 > <p><input class="wpcf7-form-control wpcf7-submit has-spinner" type="submit" value="Submit"><span class="wpcf7-spinner"></span>
                                            ^~~~~~                                                                                   
 311 | </p><div class="wpcf7-response-output" aria-hidden="true"></div>
 312 | </form>
 313 | </div>

[info] regexp match:
 307 | <p><label> Your message (optional)<br>
 308 | <span class="wpcf7-form-control-wrap" data-name="your-message"><textarea cols="40" rows="10" class="wpcf7-form-control wpcf7-textarea" aria-invalid="false" name="your-message"></textarea></span> </label>
 309 | </p>
 310 > <p><input class="wpcf7-form-control wpcf7-submit has-spinner" type="submit" value="Submit"><span class="wpcf7-spinner"></span>
                                                                                                                ^~~~~~               
 311 | </p><div class="wpcf7-response-output" aria-hidden="true"></div>
 312 | </form>
 313 | </div>

[info] regexp match:
 308 | <span class="wpcf7-form-control-wrap" data-name="your-message"><textarea cols="40" rows="10" class="wpcf7-form-control wpcf7-textarea" aria-invalid="false" name="your-message"></textarea></span> </label>
 309 | </p>
 310 | <p><input class="wpcf7-form-control wpcf7-submit has-spinner" type="submit" value="Submit"><span class="wpcf7-spinner"></span>
 311 > </p><div class="wpcf7-response-output" aria-hidden="true"></div>
                        ^~~~~~                                         
 312 | </form>
 313 | </div>
 314 | </div>

[info] regexp match:
 425 | </div>
 426 | </footer></div>
 427 | <script type="speculationrules">
 428 > {"prefetch":[{"source":"document","where":{"and":[{"href_matches":"/*"},{"not":{"href_matches":["/wp-*.php","/wp-admin/*","/wp-content/uploads/*","/wp-content/*","/wp-content/plugins/*","/wp-content/themes/rock-tune/*","/*\\?(.+)"]}},{"not":{"selector_matches":"a[rel~=\"nofollow\"]"}},{"not":{"selector_matches":".no-prefetch, .no-prefetch a"}}]},"eagerness":"conservative"}]}
                                                                                                                                                                           ^~~~~~~~~~~~~~~~~~~~~~                                                                                                                                                                                               
 429 | </script>
 430 | <script data-wp-router-options="{&quot;loadOnClientNavigation&quot;:true}" fetchpriority="low" id="@wordpress/block-library/navigation/view-js-module" src="http://127.0.0.1:32799/wp-includes/js/dist/script-modules/block-library/navigation/view.min.js?ver=96a846e1d7b789c39ab9" type="module"></script>
 431 | <script id="react-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/react.min.js?ver=18.3.1.1"></script>

[info] regexp match:
 427 | <script type="speculationrules">
 428 | {"prefetch":[{"source":"document","where":{"and":[{"href_matches":"/*"},{"not":{"href_matches":["/wp-*.php","/wp-admin/*","/wp-content/uploads/*","/wp-content/*","/wp-content/plugins/*","/wp-content/themes/rock-tune/*","/*\\?(.+)"]}},{"not":{"selector_matches":"a[rel~=\"nofollow\"]"}},{"not":{"selector_matches":".no-prefetch, .no-prefetch a"}}]},"eagerness":"conservative"}]}
 429 | </script>
 430 > <script data-wp-router-options="{&quot;loadOnClientNavigation&quot;:true}" fetchpriority="low" id="@wordpress/block-library/navigation/view-js-module" src="http://127.0.0.1:32799/wp-includes/js/dist/script-modules/block-library/navigation/view.min.js?ver=96a846e1d7b789c39ab9" type="module"></script>
                                                                                                                                                                                                                                                                   ^~~~~~~                                         
 431 | <script id="react-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/react.min.js?ver=18.3.1.1"></script>
 432 | <script id="react-dom-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/react-dom.min.js?ver=18.3.1.1"></script>
 433 | <script id="react-jsx-runtime-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/react-jsx-runtime.min.js?ver=18.3.1"></script>

[info] regexp match:
 428 | {"prefetch":[{"source":"document","where":{"and":[{"href_matches":"/*"},{"not":{"href_matches":["/wp-*.php","/wp-admin/*","/wp-content/uploads/*","/wp-content/*","/wp-content/plugins/*","/wp-content/themes/rock-tune/*","/*\\?(.+)"]}},{"not":{"selector_matches":"a[rel~=\"nofollow\"]"}},{"not":{"selector_matches":".no-prefetch, .no-prefetch a"}}]},"eagerness":"conservative"}]}
 429 | </script>
 430 | <script data-wp-router-options="{&quot;loadOnClientNavigation&quot;:true}" fetchpriority="low" id="@wordpress/block-library/navigation/view-js-module" src="http://127.0.0.1:32799/wp-includes/js/dist/script-modules/block-library/navigation/view.min.js?ver=96a846e1d7b789c39ab9" type="module"></script>
 431 > <script id="react-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/react.min.js?ver=18.3.1.1"></script>
                                                                                                  ^~~~~~~~~~~~~         
 432 | <script id="react-dom-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/react-dom.min.js?ver=18.3.1.1"></script>
 433 | <script id="react-jsx-runtime-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/react-jsx-runtime.min.js?ver=18.3.1"></script>
 434 | <script id="wp-dom-ready-js" src="http://127.0.0.1:32799/wp-includes/js/dist/dom-ready.min.js?ver=a06281ae5cf5500e9317"></script>

[info] regexp match:
 429 | </script>
 430 | <script data-wp-router-options="{&quot;loadOnClientNavigation&quot;:true}" fetchpriority="low" id="@wordpress/block-library/navigation/view-js-module" src="http://127.0.0.1:32799/wp-includes/js/dist/script-modules/block-library/navigation/view.min.js?ver=96a846e1d7b789c39ab9" type="module"></script>
 431 | <script id="react-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/react.min.js?ver=18.3.1.1"></script>
 432 > <script id="react-dom-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/react-dom.min.js?ver=18.3.1.1"></script>
                                                                                                          ^~~~~~~~~~~~~         
 433 | <script id="react-jsx-runtime-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/react-jsx-runtime.min.js?ver=18.3.1"></script>
 434 | <script id="wp-dom-ready-js" src="http://127.0.0.1:32799/wp-includes/js/dist/dom-ready.min.js?ver=a06281ae5cf5500e9317"></script>
 435 | <script id="wp-hooks-js" src="http://127.0.0.1:32799/wp-includes/js/dist/hooks.min.js?ver=7496969728ca0f95732d"></script>

[info] regexp match:
 430 | <script data-wp-router-options="{&quot;loadOnClientNavigation&quot;:true}" fetchpriority="low" id="@wordpress/block-library/navigation/view-js-module" src="http://127.0.0.1:32799/wp-includes/js/dist/script-modules/block-library/navigation/view.min.js?ver=96a846e1d7b789c39ab9" type="module"></script>
 431 | <script id="react-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/react.min.js?ver=18.3.1.1"></script>
 432 | <script id="react-dom-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/react-dom.min.js?ver=18.3.1.1"></script>
 433 > <script id="react-jsx-runtime-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/react-jsx-runtime.min.js?ver=18.3.1"></script>
                                                                                                                          ^~~~~~~~~~~         
 434 | <script id="wp-dom-ready-js" src="http://127.0.0.1:32799/wp-includes/js/dist/dom-ready.min.js?ver=a06281ae5cf5500e9317"></script>
 435 | <script id="wp-hooks-js" src="http://127.0.0.1:32799/wp-includes/js/dist/hooks.min.js?ver=7496969728ca0f95732d"></script>
 436 | <script id="wp-i18n-js" src="http://127.0.0.1:32799/wp-includes/js/dist/i18n.min.js?ver=781d11515ad3d91786ec"></script>

[info] regexp match:
 432 | <script id="react-dom-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/react-dom.min.js?ver=18.3.1.1"></script>
 433 | <script id="react-jsx-runtime-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/react-jsx-runtime.min.js?ver=18.3.1"></script>
 434 | <script id="wp-dom-ready-js" src="http://127.0.0.1:32799/wp-includes/js/dist/dom-ready.min.js?ver=a06281ae5cf5500e9317"></script>
 435 > <script id="wp-hooks-js" src="http://127.0.0.1:32799/wp-includes/js/dist/hooks.min.js?ver=7496969728ca0f95732d"></script>
                                                                                              ^~~~~~~~~~~~~~~                   
 436 | <script id="wp-i18n-js" src="http://127.0.0.1:32799/wp-includes/js/dist/i18n.min.js?ver=781d11515ad3d91786ec"></script>
 437 | <script id="wp-i18n-js-after">
 438 | wp.i18n.setLocaleData( { 'text direction\u0004ltr': [ 'ltr' ] } );

[info] regexp match:
 433 | <script id="react-jsx-runtime-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/react-jsx-runtime.min.js?ver=18.3.1"></script>
 434 | <script id="wp-dom-ready-js" src="http://127.0.0.1:32799/wp-includes/js/dist/dom-ready.min.js?ver=a06281ae5cf5500e9317"></script>
 435 | <script id="wp-hooks-js" src="http://127.0.0.1:32799/wp-includes/js/dist/hooks.min.js?ver=7496969728ca0f95732d"></script>
 436 > <script id="wp-i18n-js" src="http://127.0.0.1:32799/wp-includes/js/dist/i18n.min.js?ver=781d11515ad3d91786ec"></script>
                                                                                            ^~~~~~~~                          
 437 | <script id="wp-i18n-js-after">
 438 | wp.i18n.setLocaleData( { 'text direction\u0004ltr': [ 'ltr' ] } );
 439 | //# sourceURL=wp-i18n-js-after

[info] regexp match:
 449 | wp.apiFetch.nonceEndpoint = "http://127.0.0.1:32799/wp-admin/admin-ajax.php?action=rest-nonce";
 450 | //# sourceURL=wp-api-fetch-js-after
 451 | </script>
 452 > <script id="wp-blob-js" src="http://127.0.0.1:32799/wp-includes/js/dist/blob.min.js?ver=198af75fe06d924090d8"></script>
                                                                                            ^~~~~~~~                          
 453 | <script id="wp-block-serialization-default-parser-js" src="http://127.0.0.1:32799/wp-includes/js/dist/block-serialization-default-parser.min.js?ver=bff55bd3f1ce9df0c99c"></script>
 454 | <script id="wp-autop-js" src="http://127.0.0.1:32799/wp-includes/js/dist/autop.min.js?ver=9d0d0901b46f0a9027c9"></script>
 455 | <script id="wp-deprecated-js" src="http://127.0.0.1:32799/wp-includes/js/dist/deprecated.min.js?ver=990e85f234fee8f7d446"></script>

[info] regexp match:
 451 | </script>
 452 | <script id="wp-blob-js" src="http://127.0.0.1:32799/wp-includes/js/dist/blob.min.js?ver=198af75fe06d924090d8"></script>
 453 | <script id="wp-block-serialization-default-parser-js" src="http://127.0.0.1:32799/wp-includes/js/dist/block-serialization-default-parser.min.js?ver=bff55bd3f1ce9df0c99c"></script>
 454 > <script id="wp-autop-js" src="http://127.0.0.1:32799/wp-includes/js/dist/autop.min.js?ver=9d0d0901b46f0a9027c9"></script>
                                                                                              ^~~~~~                            
 455 | <script id="wp-deprecated-js" src="http://127.0.0.1:32799/wp-includes/js/dist/deprecated.min.js?ver=990e85f234fee8f7d446"></script>
 456 | <script id="wp-dom-js" src="http://127.0.0.1:32799/wp-includes/js/dist/dom.min.js?ver=66a6cf58e0c4cd128af0"></script>
 457 | <script id="wp-escape-html-js" src="http://127.0.0.1:32799/wp-includes/js/dist/escape-html.min.js?ver=3f093e5cca67aa0f8b56"></script>

[info] regexp match:
 452 | <script id="wp-blob-js" src="http://127.0.0.1:32799/wp-includes/js/dist/blob.min.js?ver=198af75fe06d924090d8"></script>
 453 | <script id="wp-block-serialization-default-parser-js" src="http://127.0.0.1:32799/wp-includes/js/dist/block-serialization-default-parser.min.js?ver=bff55bd3f1ce9df0c99c"></script>
 454 | <script id="wp-autop-js" src="http://127.0.0.1:32799/wp-includes/js/dist/autop.min.js?ver=9d0d0901b46f0a9027c9"></script>
 455 > <script id="wp-deprecated-js" src="http://127.0.0.1:32799/wp-includes/js/dist/deprecated.min.js?ver=990e85f234fee8f7d446"></script>
                                                                                                        ^~~~~~~~                          
 456 | <script id="wp-dom-js" src="http://127.0.0.1:32799/wp-includes/js/dist/dom.min.js?ver=66a6cf58e0c4cd128af0"></script>
 457 | <script id="wp-escape-html-js" src="http://127.0.0.1:32799/wp-includes/js/dist/escape-html.min.js?ver=3f093e5cca67aa0f8b56"></script>
 458 | <script id="wp-element-js" src="http://127.0.0.1:32799/wp-includes/js/dist/element.min.js?ver=15ba804677f72a8db97b"></script>

[info] regexp match:
 453 | <script id="wp-block-serialization-default-parser-js" src="http://127.0.0.1:32799/wp-includes/js/dist/block-serialization-default-parser.min.js?ver=bff55bd3f1ce9df0c99c"></script>
 454 | <script id="wp-autop-js" src="http://127.0.0.1:32799/wp-includes/js/dist/autop.min.js?ver=9d0d0901b46f0a9027c9"></script>
 455 | <script id="wp-deprecated-js" src="http://127.0.0.1:32799/wp-includes/js/dist/deprecated.min.js?ver=990e85f234fee8f7d446"></script>
 456 > <script id="wp-dom-js" src="http://127.0.0.1:32799/wp-includes/js/dist/dom.min.js?ver=66a6cf58e0c4cd128af0"></script>
                                                                                          ^~~~~~~                           
 457 | <script id="wp-escape-html-js" src="http://127.0.0.1:32799/wp-includes/js/dist/escape-html.min.js?ver=3f093e5cca67aa0f8b56"></script>
 458 | <script id="wp-element-js" src="http://127.0.0.1:32799/wp-includes/js/dist/element.min.js?ver=15ba804677f72a8db97b"></script>
 459 | <script id="wp-is-shallow-equal-js" src="http://127.0.0.1:32799/wp-includes/js/dist/is-shallow-equal.min.js?ver=5d84b9f3cb50d2ce7d04"></script>

[info] regexp match:
 454 | <script id="wp-autop-js" src="http://127.0.0.1:32799/wp-includes/js/dist/autop.min.js?ver=9d0d0901b46f0a9027c9"></script>
 455 | <script id="wp-deprecated-js" src="http://127.0.0.1:32799/wp-includes/js/dist/deprecated.min.js?ver=990e85f234fee8f7d446"></script>
 456 | <script id="wp-dom-js" src="http://127.0.0.1:32799/wp-includes/js/dist/dom.min.js?ver=66a6cf58e0c4cd128af0"></script>
 457 > <script id="wp-escape-html-js" src="http://127.0.0.1:32799/wp-includes/js/dist/escape-html.min.js?ver=3f093e5cca67aa0f8b56"></script>
                                                                                                          ^~~~~~                            
 458 | <script id="wp-element-js" src="http://127.0.0.1:32799/wp-includes/js/dist/element.min.js?ver=15ba804677f72a8db97b"></script>
 459 | <script id="wp-is-shallow-equal-js" src="http://127.0.0.1:32799/wp-includes/js/dist/is-shallow-equal.min.js?ver=5d84b9f3cb50d2ce7d04"></script>
 460 | <script id="wp-keycodes-js" src="http://127.0.0.1:32799/wp-includes/js/dist/keycodes.min.js?ver=aa1a141e3468afe7f852"></script>

[info] regexp match:
 455 | <script id="wp-deprecated-js" src="http://127.0.0.1:32799/wp-includes/js/dist/deprecated.min.js?ver=990e85f234fee8f7d446"></script>
 456 | <script id="wp-dom-js" src="http://127.0.0.1:32799/wp-includes/js/dist/dom.min.js?ver=66a6cf58e0c4cd128af0"></script>
 457 | <script id="wp-escape-html-js" src="http://127.0.0.1:32799/wp-includes/js/dist/escape-html.min.js?ver=3f093e5cca67aa0f8b56"></script>
 458 > <script id="wp-element-js" src="http://127.0.0.1:32799/wp-includes/js/dist/element.min.js?ver=15ba804677f72a8db97b"></script>
                                                                                                  ^~~~~~~                           
 459 | <script id="wp-is-shallow-equal-js" src="http://127.0.0.1:32799/wp-includes/js/dist/is-shallow-equal.min.js?ver=5d84b9f3cb50d2ce7d04"></script>
 460 | <script id="wp-keycodes-js" src="http://127.0.0.1:32799/wp-includes/js/dist/keycodes.min.js?ver=aa1a141e3468afe7f852"></script>
 461 | <script id="wp-priority-queue-js" src="http://127.0.0.1:32799/wp-includes/js/dist/priority-queue.min.js?ver=1f0e89e247bc0bd3f9b9"></script>

[info] regexp match:
 456 | <script id="wp-dom-js" src="http://127.0.0.1:32799/wp-includes/js/dist/dom.min.js?ver=66a6cf58e0c4cd128af0"></script>
 457 | <script id="wp-escape-html-js" src="http://127.0.0.1:32799/wp-includes/js/dist/escape-html.min.js?ver=3f093e5cca67aa0f8b56"></script>
 458 | <script id="wp-element-js" src="http://127.0.0.1:32799/wp-includes/js/dist/element.min.js?ver=15ba804677f72a8db97b"></script>
 459 > <script id="wp-is-shallow-equal-js" src="http://127.0.0.1:32799/wp-includes/js/dist/is-shallow-equal.min.js?ver=5d84b9f3cb50d2ce7d04"></script>
                                                                                                                    ^~~~~~                            
 460 | <script id="wp-keycodes-js" src="http://127.0.0.1:32799/wp-includes/js/dist/keycodes.min.js?ver=aa1a141e3468afe7f852"></script>
 461 | <script id="wp-priority-queue-js" src="http://127.0.0.1:32799/wp-includes/js/dist/priority-queue.min.js?ver=1f0e89e247bc0bd3f9b9"></script>
 462 | <script id="wp-undo-manager-js" src="http://127.0.0.1:32799/wp-includes/js/dist/undo-manager.min.js?ver=27bb0ae036a2c9d4a1b5"></script>

[info] regexp match:
 458 | <script id="wp-element-js" src="http://127.0.0.1:32799/wp-includes/js/dist/element.min.js?ver=15ba804677f72a8db97b"></script>
 459 | <script id="wp-is-shallow-equal-js" src="http://127.0.0.1:32799/wp-includes/js/dist/is-shallow-equal.min.js?ver=5d84b9f3cb50d2ce7d04"></script>
 460 | <script id="wp-keycodes-js" src="http://127.0.0.1:32799/wp-includes/js/dist/keycodes.min.js?ver=aa1a141e3468afe7f852"></script>
 461 > <script id="wp-priority-queue-js" src="http://127.0.0.1:32799/wp-includes/js/dist/priority-queue.min.js?ver=1f0e89e247bc0bd3f9b9"></script>
                                                                                                                ^~~~~~                            
 462 | <script id="wp-undo-manager-js" src="http://127.0.0.1:32799/wp-includes/js/dist/undo-manager.min.js?ver=27bb0ae036a2c9d4a1b5"></script>
 463 | <script id="wp-compose-js" src="http://127.0.0.1:32799/wp-includes/js/dist/compose.min.js?ver=edb5a8c0b5bf71686403"></script>
 464 | <script id="wp-private-apis-js" src="http://127.0.0.1:32799/wp-includes/js/dist/private-apis.min.js?ver=835912f0086b9e59aed4"></script>

[info] regexp match:
 459 | <script id="wp-is-shallow-equal-js" src="http://127.0.0.1:32799/wp-includes/js/dist/is-shallow-equal.min.js?ver=5d84b9f3cb50d2ce7d04"></script>
 460 | <script id="wp-keycodes-js" src="http://127.0.0.1:32799/wp-includes/js/dist/keycodes.min.js?ver=aa1a141e3468afe7f852"></script>
 461 | <script id="wp-priority-queue-js" src="http://127.0.0.1:32799/wp-includes/js/dist/priority-queue.min.js?ver=1f0e89e247bc0bd3f9b9"></script>
 462 > <script id="wp-undo-manager-js" src="http://127.0.0.1:32799/wp-includes/js/dist/undo-manager.min.js?ver=27bb0ae036a2c9d4a1b5"></script>
                                                                                                            ^~~~~~~                           
 463 | <script id="wp-compose-js" src="http://127.0.0.1:32799/wp-includes/js/dist/compose.min.js?ver=edb5a8c0b5bf71686403"></script>
 464 | <script id="wp-private-apis-js" src="http://127.0.0.1:32799/wp-includes/js/dist/private-apis.min.js?ver=835912f0086b9e59aed4"></script>
 465 | <script id="wp-redux-routine-js" src="http://127.0.0.1:32799/wp-includes/js/dist/redux-routine.min.js?ver=64f9f5001aabc046c605"></script>

[info] regexp match:
 461 | <script id="wp-priority-queue-js" src="http://127.0.0.1:32799/wp-includes/js/dist/priority-queue.min.js?ver=1f0e89e247bc0bd3f9b9"></script>
 462 | <script id="wp-undo-manager-js" src="http://127.0.0.1:32799/wp-includes/js/dist/undo-manager.min.js?ver=27bb0ae036a2c9d4a1b5"></script>
 463 | <script id="wp-compose-js" src="http://127.0.0.1:32799/wp-includes/js/dist/compose.min.js?ver=edb5a8c0b5bf71686403"></script>
 464 > <script id="wp-private-apis-js" src="http://127.0.0.1:32799/wp-includes/js/dist/private-apis.min.js?ver=835912f0086b9e59aed4"></script>
                                                                                                            ^~~~~~~~~~~                       
 465 | <script id="wp-redux-routine-js" src="http://127.0.0.1:32799/wp-includes/js/dist/redux-routine.min.js?ver=64f9f5001aabc046c605"></script>
 466 | <script id="wp-data-js" src="http://127.0.0.1:32799/wp-includes/js/dist/data.min.js?ver=1756b6a2676c1b3369ab"></script>
 467 | <script id="wp-data-js-after">

[info] regexp match:
 462 | <script id="wp-undo-manager-js" src="http://127.0.0.1:32799/wp-includes/js/dist/undo-manager.min.js?ver=27bb0ae036a2c9d4a1b5"></script>
 463 | <script id="wp-compose-js" src="http://127.0.0.1:32799/wp-includes/js/dist/compose.min.js?ver=edb5a8c0b5bf71686403"></script>
 464 | <script id="wp-private-apis-js" src="http://127.0.0.1:32799/wp-includes/js/dist/private-apis.min.js?ver=835912f0086b9e59aed4"></script>
 465 > <script id="wp-redux-routine-js" src="http://127.0.0.1:32799/wp-includes/js/dist/redux-routine.min.js?ver=64f9f5001aabc046c605"></script>
                                                                                                              ^~~~~~~                           
 466 | <script id="wp-data-js" src="http://127.0.0.1:32799/wp-includes/js/dist/data.min.js?ver=1756b6a2676c1b3369ab"></script>
 467 | <script id="wp-data-js-after">
 468 | ( function() {

[info] regexp match:
 463 | <script id="wp-compose-js" src="http://127.0.0.1:32799/wp-includes/js/dist/compose.min.js?ver=edb5a8c0b5bf71686403"></script>
 464 | <script id="wp-private-apis-js" src="http://127.0.0.1:32799/wp-includes/js/dist/private-apis.min.js?ver=835912f0086b9e59aed4"></script>
 465 | <script id="wp-redux-routine-js" src="http://127.0.0.1:32799/wp-includes/js/dist/redux-routine.min.js?ver=64f9f5001aabc046c605"></script>
 466 > <script id="wp-data-js" src="http://127.0.0.1:32799/wp-includes/js/dist/data.min.js?ver=1756b6a2676c1b3369ab"></script>
                                                                                            ^~~~~~~~~                         
 467 | <script id="wp-data-js-after">
 468 | ( function() {
 469 | 	var userId = 0;

[info] regexp match:
 473 | } )();
 474 | //# sourceURL=wp-data-js-after
 475 | </script>
 476 > <script id="wp-html-entities-js" src="http://127.0.0.1:32799/wp-includes/js/dist/html-entities.min.js?ver=8c6fa5b869dfeadc4af2"></script>
                                                                                                              ^~~~~~                            
 477 | <script id="wp-rich-text-js" src="http://127.0.0.1:32799/wp-includes/js/dist/rich-text.min.js?ver=16449e6108f48327f368"></script>
 478 | <script id="wp-shortcode-js" src="http://127.0.0.1:32799/wp-includes/js/dist/shortcode.min.js?ver=11742fe18cc215d3d5ab"></script>
 479 | <script id="wp-warning-js" src="http://127.0.0.1:32799/wp-includes/js/dist/warning.min.js?ver=36fdbdc984d93aee8a97"></script>

[info] regexp match:
 474 | //# sourceURL=wp-data-js-after
 475 | </script>
 476 | <script id="wp-html-entities-js" src="http://127.0.0.1:32799/wp-includes/js/dist/html-entities.min.js?ver=8c6fa5b869dfeadc4af2"></script>
 477 > <script id="wp-rich-text-js" src="http://127.0.0.1:32799/wp-includes/js/dist/rich-text.min.js?ver=16449e6108f48327f368"></script>
                                                                                                      ^~~~~~~~~~                        
 478 | <script id="wp-shortcode-js" src="http://127.0.0.1:32799/wp-includes/js/dist/shortcode.min.js?ver=11742fe18cc215d3d5ab"></script>
 479 | <script id="wp-warning-js" src="http://127.0.0.1:32799/wp-includes/js/dist/warning.min.js?ver=36fdbdc984d93aee8a97"></script>
 480 | <script id="wp-blocks-js" src="http://127.0.0.1:32799/wp-includes/js/dist/blocks.min.js?ver=ef38e42500165bfda301"></script>

[info] regexp match:
 475 | </script>
 476 | <script id="wp-html-entities-js" src="http://127.0.0.1:32799/wp-includes/js/dist/html-entities.min.js?ver=8c6fa5b869dfeadc4af2"></script>
 477 | <script id="wp-rich-text-js" src="http://127.0.0.1:32799/wp-includes/js/dist/rich-text.min.js?ver=16449e6108f48327f368"></script>
 478 > <script id="wp-shortcode-js" src="http://127.0.0.1:32799/wp-includes/js/dist/shortcode.min.js?ver=11742fe18cc215d3d5ab"></script>
                                                                                                      ^~~~~~~~~~                        
 479 | <script id="wp-warning-js" src="http://127.0.0.1:32799/wp-includes/js/dist/warning.min.js?ver=36fdbdc984d93aee8a97"></script>
 480 | <script id="wp-blocks-js" src="http://127.0.0.1:32799/wp-includes/js/dist/blocks.min.js?ver=ef38e42500165bfda301"></script>
 481 | <script id="moment-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/moment.min.js?ver=2.30.1"></script>

[info] regexp match:
 476 | <script id="wp-html-entities-js" src="http://127.0.0.1:32799/wp-includes/js/dist/html-entities.min.js?ver=8c6fa5b869dfeadc4af2"></script>
 477 | <script id="wp-rich-text-js" src="http://127.0.0.1:32799/wp-includes/js/dist/rich-text.min.js?ver=16449e6108f48327f368"></script>
 478 | <script id="wp-shortcode-js" src="http://127.0.0.1:32799/wp-includes/js/dist/shortcode.min.js?ver=11742fe18cc215d3d5ab"></script>
 479 > <script id="wp-warning-js" src="http://127.0.0.1:32799/wp-includes/js/dist/warning.min.js?ver=36fdbdc984d93aee8a97"></script>
                                                                                                  ^~~~~~~                           
 480 | <script id="wp-blocks-js" src="http://127.0.0.1:32799/wp-includes/js/dist/blocks.min.js?ver=ef38e42500165bfda301"></script>
 481 | <script id="moment-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/moment.min.js?ver=2.30.1"></script>
 482 | <script id="moment-js-after">

[info] regexp match:
 478 | <script id="wp-shortcode-js" src="http://127.0.0.1:32799/wp-includes/js/dist/shortcode.min.js?ver=11742fe18cc215d3d5ab"></script>
 479 | <script id="wp-warning-js" src="http://127.0.0.1:32799/wp-includes/js/dist/warning.min.js?ver=36fdbdc984d93aee8a97"></script>
 480 | <script id="wp-blocks-js" src="http://127.0.0.1:32799/wp-includes/js/dist/blocks.min.js?ver=ef38e42500165bfda301"></script>
 481 > <script id="moment-js" src="http://127.0.0.1:32799/wp-includes/js/dist/vendor/moment.min.js?ver=2.30.1"></script>
                                                                                                    ^~~~~~~~~~~         
 482 | <script id="moment-js-after">
 483 | moment.updateLocale( 'en_US', {"months":["January","February","March","April","May","June","July","August","September","October","November","December"],"monthsShort":["Jan","Feb","Mar","Apr","May","Jun","Jul","Aug","Sep","Oct","Nov","Dec"],"weekdays":["Sunday","Monday","Tuesday","Wednesday","Thursday","Friday","Saturday"],"weekdaysShort":["Sun","Mon","Tue","Wed","Thu","Fri","Sat"],"week":{"dow":1},"longDateFormat":{"LT":"g:i a","LTS":null,"L":null,"LL":"F j, Y","LLL":"F j, Y g:i a","LLLL":null}} );
 484 | //# sourceURL=moment-js-after

[info] regexp match:
 489 | //# sourceURL=wp-date-js-after
 490 | </script>
 491 | <script id="wp-primitives-js" src="http://127.0.0.1:32799/wp-includes/js/dist/primitives.min.js?ver=a5c905ec27bcd76ef287"></script>
 492 > <script id="wp-components-js" src="http://127.0.0.1:32799/wp-includes/js/dist/components.min.js?ver=5dedfe13f08880193a28"></script>
                                                                                                        ^~~~~~                            
 493 | <script id="wp-keyboard-shortcuts-js" src="http://127.0.0.1:32799/wp-includes/js/dist/keyboard-shortcuts.min.js?ver=2ed78d3b4c23f38804e0"></script>
 494 | <script id="wp-commands-js" src="http://127.0.0.1:32799/wp-includes/js/dist/commands.min.js?ver=e3d8bba53f4ffea4fcd2"></script>
 495 | <script id="wp-notices-js" src="http://127.0.0.1:32799/wp-includes/js/dist/notices.min.js?ver=218d0173a31ae7269246"></script>

[info] regexp match:
 490 | </script>
 491 | <script id="wp-primitives-js" src="http://127.0.0.1:32799/wp-includes/js/dist/primitives.min.js?ver=a5c905ec27bcd76ef287"></script>
 492 | <script id="wp-components-js" src="http://127.0.0.1:32799/wp-includes/js/dist/components.min.js?ver=5dedfe13f08880193a28"></script>
 493 > <script id="wp-keyboard-shortcuts-js" src="http://127.0.0.1:32799/wp-includes/js/dist/keyboard-shortcuts.min.js?ver=2ed78d3b4c23f38804e0"></script>
                                                                                                                        ^~~~~~                            
 494 | <script id="wp-commands-js" src="http://127.0.0.1:32799/wp-includes/js/dist/commands.min.js?ver=e3d8bba53f4ffea4fcd2"></script>
 495 | <script id="wp-notices-js" src="http://127.0.0.1:32799/wp-includes/js/dist/notices.min.js?ver=218d0173a31ae7269246"></script>
 496 | <script id="wp-preferences-persistence-js" src="http://127.0.0.1:32799/wp-includes/js/dist/preferences-persistence.min.js?ver=e8033be98338d1861bca"></script>

[info] regexp match:
 492 | <script id="wp-components-js" src="http://127.0.0.1:32799/wp-includes/js/dist/components.min.js?ver=5dedfe13f08880193a28"></script>
 493 | <script id="wp-keyboard-shortcuts-js" src="http://127.0.0.1:32799/wp-includes/js/dist/keyboard-shortcuts.min.js?ver=2ed78d3b4c23f38804e0"></script>
 494 | <script id="wp-commands-js" src="http://127.0.0.1:32799/wp-includes/js/dist/commands.min.js?ver=e3d8bba53f4ffea4fcd2"></script>
 495 > <script id="wp-notices-js" src="http://127.0.0.1:32799/wp-includes/js/dist/notices.min.js?ver=218d0173a31ae7269246"></script>
                                                                                                  ^~~~~~~~                          
 496 | <script id="wp-preferences-persistence-js" src="http://127.0.0.1:32799/wp-includes/js/dist/preferences-persistence.min.js?ver=e8033be98338d1861bca"></script>
 497 | <script id="wp-preferences-js" src="http://127.0.0.1:32799/wp-includes/js/dist/preferences.min.js?ver=035813168e404aa30193"></script>
 498 | <script id="wp-preferences-js-after">

[info] regexp match:
 494 | <script id="wp-commands-js" src="http://127.0.0.1:32799/wp-includes/js/dist/commands.min.js?ver=e3d8bba53f4ffea4fcd2"></script>
 495 | <script id="wp-notices-js" src="http://127.0.0.1:32799/wp-includes/js/dist/notices.min.js?ver=218d0173a31ae7269246"></script>
 496 | <script id="wp-preferences-persistence-js" src="http://127.0.0.1:32799/wp-includes/js/dist/preferences-persistence.min.js?ver=e8033be98338d1861bca"></script>
 497 > <script id="wp-preferences-js" src="http://127.0.0.1:32799/wp-includes/js/dist/preferences.min.js?ver=035813168e404aa30193"></script>
                                                                                                          ^~~~~~~~~~~~~~                    
 498 | <script id="wp-preferences-js-after">
 499 | ( function() {
 500 | 				var serverData = false;

[info] regexp match:
 507 | </script>
 508 | <script id="wp-style-engine-js" src="http://127.0.0.1:32799/wp-includes/js/dist/style-engine.min.js?ver=faa37ce61b7ec8394b2a"></script>
 509 | <script id="wp-theme-js" src="http://127.0.0.1:32799/wp-includes/js/dist/theme.min.js?ver=e22ce547a4420507b323"></script>
 510 > <script id="wp-token-list-js" src="http://127.0.0.1:32799/wp-includes/js/dist/token-list.min.js?ver=16f0aebdd39d87c2a84b"></script>
                                                                                                        ^~~~~~~                           
 511 | <script id="wp-upload-media-js" src="http://127.0.0.1:32799/wp-includes/js/dist/upload-media.min.js?ver=d359c2cccf866d7082d2"></script>
 512 | <script id="wp-block-editor-js" src="http://127.0.0.1:32799/wp-includes/js/dist/block-editor.min.js?ver=93c3566b7f24c15b7e17"></script>
 513 | <script id="rock-tune-header-search-script-js" src="http://127.0.0.1:32799/wp-content/themes/rock-tune/inc/blocks/dist/header-search.js?ver=1718671541"></script>

[info] regexp match:
 509 | <script id="wp-theme-js" src="http://127.0.0.1:32799/wp-includes/js/dist/theme.min.js?ver=e22ce547a4420507b323"></script>
 510 | <script id="wp-token-list-js" src="http://127.0.0.1:32799/wp-includes/js/dist/token-list.min.js?ver=16f0aebdd39d87c2a84b"></script>
 511 | <script id="wp-upload-media-js" src="http://127.0.0.1:32799/wp-includes/js/dist/upload-media.min.js?ver=d359c2cccf866d7082d2"></script>
 512 > <script id="wp-block-editor-js" src="http://127.0.0.1:32799/wp-includes/js/dist/block-editor.min.js?ver=93c3566b7f24c15b7e17"></script>
                                                                                                            ^~~~~~~                           
 513 | <script id="rock-tune-header-search-script-js" src="http://127.0.0.1:32799/wp-content/themes/rock-tune/inc/blocks/dist/header-search.js?ver=1718671541"></script>
 514 | <script id="rock-tune-header-search-custom-script-js" src="http://127.0.0.1:32799/wp-content/themes/rock-tune/assets/js/header-search.js?ver=1718671541"></script>
 515 | <script id="rock-tune-script-js" src="http://127.0.0.1:32799/wp-content/themes/rock-tune/assets/js/custom.js?ver=1718671541"></script>

[info] regexp match:
 510 | <script id="wp-token-list-js" src="http://127.0.0.1:32799/wp-includes/js/dist/token-list.min.js?ver=16f0aebdd39d87c2a84b"></script>
 511 | <script id="wp-upload-media-js" src="http://127.0.0.1:32799/wp-includes/js/dist/upload-media.min.js?ver=d359c2cccf866d7082d2"></script>
 512 | <script id="wp-block-editor-js" src="http://127.0.0.1:32799/wp-includes/js/dist/block-editor.min.js?ver=93c3566b7f24c15b7e17"></script>
 513 > <script id="rock-tune-header-search-script-js" src="http://127.0.0.1:32799/wp-content/themes/rock-tune/inc/blocks/dist/header-search.js?ver=1718671541"></script>
                                                                                                                                                ^~~~~~~~~~~~~~~         
 514 | <script id="rock-tune-header-search-custom-script-js" src="http://127.0.0.1:32799/wp-content/themes/rock-tune/assets/js/header-search.js?ver=1718671541"></script>
 515 | <script id="rock-tune-script-js" src="http://127.0.0.1:32799/wp-content/themes/rock-tune/assets/js/custom.js?ver=1718671541"></script>
 516 | <script id="wp-emoji-settings" type="application/json">

[info] regexp match:
 511 | <script id="wp-upload-media-js" src="http://127.0.0.1:32799/wp-includes/js/dist/upload-media.min.js?ver=d359c2cccf866d7082d2"></script>
 512 | <script id="wp-block-editor-js" src="http://127.0.0.1:32799/wp-includes/js/dist/block-editor.min.js?ver=93c3566b7f24c15b7e17"></script>
 513 | <script id="rock-tune-header-search-script-js" src="http://127.0.0.1:32799/wp-content/themes/rock-tune/inc/blocks/dist/header-search.js?ver=1718671541"></script>
 514 > <script id="rock-tune-header-search-custom-script-js" src="http://127.0.0.1:32799/wp-content/themes/rock-tune/assets/js/header-search.js?ver=1718671541"></script>
                                                                                                                                                 ^~~~~~~~~~~~~~~         
 515 | <script id="rock-tune-script-js" src="http://127.0.0.1:32799/wp-content/themes/rock-tune/assets/js/custom.js?ver=1718671541"></script>
 516 | <script id="wp-emoji-settings" type="application/json">
 517 | {"baseUrl":"https://s.w.org/images/core/emoji/17.0.2/72x72/","ext":".png","svgUrl":"https://s.w.org/images/core/emoji/17.0.2/svg/","svgExt":".svg","source":{"concatemoji":"http://127.0.0.1:32799/wp-includes/js/wp-emoji-release.min.js?ver=7.0"}}

[info] regexp match:
 512 | <script id="wp-block-editor-js" src="http://127.0.0.1:32799/wp-includes/js/dist/block-editor.min.js?ver=93c3566b7f24c15b7e17"></script>
 513 | <script id="rock-tune-header-search-script-js" src="http://127.0.0.1:32799/wp-content/themes/rock-tune/inc/blocks/dist/header-search.js?ver=1718671541"></script>
 514 | <script id="rock-tune-header-search-custom-script-js" src="http://127.0.0.1:32799/wp-content/themes/rock-tune/assets/js/header-search.js?ver=1718671541"></script>
 515 > <script id="rock-tune-script-js" src="http://127.0.0.1:32799/wp-content/themes/rock-tune/assets/js/custom.js?ver=1718671541"></script>
                                                                                                                     ^~~~~~~~~~~~~~~         
 516 | <script id="wp-emoji-settings" type="application/json">
 517 | {"baseUrl":"https://s.w.org/images/core/emoji/17.0.2/72x72/","ext":".png","svgUrl":"https://s.w.org/images/core/emoji/17.0.2/svg/","svgExt":".svg","source":{"concatemoji":"http://127.0.0.1:32799/wp-includes/js/wp-emoji-release.min.js?ver=7.0"}}
 518 | </script>

[info] regexp match:
 514 | <script id="rock-tune-header-search-custom-script-js" src="http://127.0.0.1:32799/wp-content/themes/rock-tune/assets/js/header-search.js?ver=1718671541"></script>
 515 | <script id="rock-tune-script-js" src="http://127.0.0.1:32799/wp-content/themes/rock-tune/assets/js/custom.js?ver=1718671541"></script>
 516 | <script id="wp-emoji-settings" type="application/json">
 517 > {"baseUrl":"https://s.w.org/images/core/emoji/17.0.2/72x72/","ext":".png","svgUrl":"https://s.w.org/images/core/emoji/17.0.2/svg/","svgExt":".svg","source":{"concatemoji":"http://127.0.0.1:32799/wp-includes/js/wp-emoji-release.min.js?ver=7.0"}}
                                                                                                                                                                                                                                                  ^~~~~~~~ 
 518 | </script>
 519 | <script type="module">
 520 | /*! This file is auto-generated */

``````````

## STDERR

(empty)
