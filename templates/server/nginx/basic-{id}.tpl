#=========================================================================#
# Default Web Domain Template                                             #
# DO NOT MODIFY THIS FILE! CHANGES WILL BE LOST WHEN REBUILDING DOMAINS   #
# https://hestiacp.com/docs/server-administration/web-templates.html      #
#=========================================================================#
server {
	listen      %ip%:%proxy_port%;
	server_name %domain_idn% %alias_idn%;
	error_log   /var/log/%web_system%/domains/%domain%.error.log error;

	include %home%/%user%/conf/web/%domain%/nginx.forcessl.conf*;
	gzip off;

    # CORS headers for tracking endpoint
	location /g/collect {
	    proxy_pass {{.DockerHost}}:{{.DockerServerPort}};
		# if google scripts - i think
		# https://www.google-analytics.com/g/collect$is_args$args;

	    # Remove any CORS headers coming from the backend
	    proxy_hide_header Access-Control-Allow-Origin;
	    proxy_hide_header Access-Control-Allow-Methods;
	    proxy_hide_header Access-Control-Allow-Headers;
	    proxy_hide_header Access-Control-Allow-Credentials;

	    # Add your own CORS headers
	    add_header 'Access-Control-Allow-Origin' '{{.DomainUrl}}' always;
	    add_header 'Access-Control-Allow-Methods' 'GET, POST, OPTIONS' always;
	    add_header 'Access-Control-Allow-Headers' 'Content-Type, Authorization' always;
	    add_header 'Access-Control-Allow-Credentials' 'true' always;

	    # Handle preflight OPTIONS request
	    if ($request_method = 'OPTIONS') {
    		add_header 'Content-Type' 'text/plain charset=UTF-8';
    		add_header 'Content-Length' 0;
    		return 204;
	    }
	}

	# Serve GTM debug paths from local container
    location ~ ^/gtm/debug {
        proxy_pass {{.DockerHost}}:{{.DockerServerPort}};
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }

    location ~ ^/gtm/ {
        proxy_pass {{.DockerHost}}:{{.DockerServerPort}};
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }

    # Allow GA resources to load directly from Google
    location ~ ^/(collect|analytics) {
        proxy_pass https://www.google-analytics.com;
    }

    location = /gtm.js {
        proxy_pass https://www.googletagmanager.com/gtm.js$is_args$args;
    	proxy_set_header Host www.googletagmanager.com;
    	proxy_set_header Accept-Encoding "";
    	proxy_set_header User-Agent $http_user_agent;
    	proxy_set_header Referer $http_referer;
        proxy_ssl_server_name on;
    }

    location = /ns.html {
        proxy_pass https://www.googletagmanager.com/ns.html$is_args$args;
    	proxy_set_header Host www.googletagmanager.com;
    	proxy_set_header User-Agent $http_user_agent;
    	proxy_set_header Referer $http_referer;
    	proxy_set_header Accept-Encoding "";
        proxy_ssl_server_name on;
    }

    # Proxy gtag/js
    location = /gtag/js {
        proxy_pass https://www.googletagmanager.com/gtag/js$is_args$args;
        proxy_set_header Host www.googletagmanager.com;
        proxy_set_header Accept-Encoding "";
        proxy_set_header User-Agent $http_user_agent;
        proxy_set_header Referer $http_referer;
    }


	location ~ /\.(?!well-known\/|file) {
		deny all;
		return 404;
	}


    location / {
        proxy_pass {{.DockerHost}}:{{.DockerServerPort}};   # Replace PORT with your Docker app's non-SSL port
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;

        proxy_http_version 1.1;
        proxy_buffering off;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
    }

    location @fallback {
        proxy_pass http://%ip%:%web_port%;
    }


	location /error/ {
		alias %home%/%user%/web/%domain%/document_errors/;
	}

	include %home%/%user%/conf/web/%domain%/nginx.conf_*;
}