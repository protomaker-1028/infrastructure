# Use Ubuntu 20.04 (matches MongoDB BI Connector dependencies)
FROM --platform=linux/amd64 ubuntu:20.04

# Set environment variables
ENV MONGO_BI_CONNECTOR_VERSION=2.14.26
ENV DEBIAN_FRONTEND=noninteractive

# Install necessary packages
RUN apt-get update && \
    apt-get install -y wget curl ca-certificates && \
    apt-get clean && \
    rm -rf /var/lib/apt/lists/*

# Download and install MongoDB BI Connector (x86_64 - no ARM64 available)
RUN wget https://info-mongodb-com.s3.amazonaws.com/mongodb-bi/v2/mongodb-bi-linux-x86_64-ubuntu2004-v${MONGO_BI_CONNECTOR_VERSION}.tgz && \
    tar -xzf mongodb-bi-linux-x86_64-ubuntu2004-v${MONGO_BI_CONNECTOR_VERSION}.tgz -C /opt/ && \
    ln -s /opt/mongodb-bi-linux-x86_64-ubuntu2004-v${MONGO_BI_CONNECTOR_VERSION}/bin/* /usr/local/bin/ && \
    rm mongodb-bi-linux-x86_64-ubuntu2004-v${MONGO_BI_CONNECTOR_VERSION}.tgz

# Create logs directory
RUN mkdir -p /logs

# Create a configuration file for the BI Connector
COPY mongosqld.conf /etc/mongosqld.conf

# Expose the port for MongoDB BI Connector
EXPOSE 3307

# Command to run MongoDB BI Connector
CMD ["mongosqld", "--config", "/etc/mongosqld.conf"]