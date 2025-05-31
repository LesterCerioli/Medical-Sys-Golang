# Base image
FROM docker.elastic.co/elasticsearch/elasticsearch:8.10.0

# Set environment variables for authentication
ENV discovery.type=single-node
ENV ELASTIC_PASSWORD=elasticpassword
ENV xpack.security.enabled=true
ENV xpack.security.authc.api_key.enabled=true

# Declare the volume for persistent data
VOLUME /usr/share/elasticsearch/data

# Set the default user to root to install additional tools
USER root

# Install any additional dependencies (optional)
RUN apt-get update && apt-get install -y curl && rm -rf /var/lib/apt/lists/*

# Switch back to Elasticsearch user
USER elasticsearch

# Expose default Elasticsearch ports
EXPOSE 9200 9300

# Default entrypoint
ENTRYPOINT ["/bin/tini", "--", "/usr/local/bin/docker-entrypoint.sh"]

# Default command
CMD ["eswrapper"]
