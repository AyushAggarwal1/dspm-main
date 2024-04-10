FROM container-registry.oracle.com/database/enterprise:latest
USER root
WORKDIR /
RUN yum update -y
RUN yum install vim curl wget lsof -y

COPY ./bin/dbscanner /
RUN mkdir -p /dbscannerdir
COPY ./ /dbscannerdir
COPY ./config /config
ENV ORACLE_PWD=password
ENV DBSCANNER_CONFIGDIR=/config
ENV CD_HOST=http://127.0.0.1:8000/
ENV CLOUD_ENV=AWS
USER oracle
RUN lsnrctl start
RUN dbstart $ORACLE_HOME
CMD ["bash"]
