FROM grafana/grafana:13.1.0@sha256:121a7a9ece6dc10b969f1f96eed64b4f07dfac0d0b8abc070f7cb83bbde86f63

USER root
RUN grafana cli plugins install grafana-clickhouse-datasource 4.15.0
USER 472
