FROM postgres:18-trixie

RUN apt-get update \
    && apt-get install -y --no-install-recommends  \
    postgresql-18-postgis-3  \
    postgresql-18-postgis-3-scripts \
    postgresql-18-unit \
    && rm -rf /var/lib/apt/lists/*


RUN mkdir -p /docker-entrypoint-initdb.d
COPY ./initdb.sh /docker-entrypoint-initdb.d/10_init_extensions.sh
