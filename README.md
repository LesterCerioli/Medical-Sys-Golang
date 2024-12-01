# Elastic Search
- run docker-compose -f docker-compose.yaml up -d

## Accrss test

- run docker ps

CONTAINER ID   IMAGE                                                  COMMAND                  CREATED          STATUS          PORTS                                                                                  NAMES
b713df3bb63f   docker.elastic.co/elasticsearch/elasticsearch:7.17.2   "/bin/tini -- /usr/l…"   20 minutes ago   Up 20 minutes   0.0.0.0:9200->9200/tcp, :::9200->9200/tcp, 0.0.0.0:9300->9300/tcp, :::9300->9300/tcp   elasticsearch

=> Check Cluster Health?

curl -X GET "http://localhost:9200/_cluster/health?pretty"


lester@dt100:~/Documents/repositories/azure/Medical-SAS-BackEnd/medical-sas-api$ curl -X GET "http://localhost:9200/_cluster/health?pretty"
{
  "cluster_name" : "docker-cluster",
  "status" : "green",
  "timed_out" : false,
  "number_of_nodes" : 1,
  "number_of_data_nodes" : 1,
  "active_primary_shards" : 3,
  "active_shards" : 3,
  "relocating_shards" : 0,
  "initializing_shards" : 0,
  "unassigned_shards" : 0,
  "delayed_unassigned_shards" : 0,
  "number_of_pending_tasks" : 0,
  "number_of_in_flight_fetch" : 0,
  "task_max_waiting_in_queue_millis" : 0,
  "active_shards_percent_as_number" : 100.0
}

lester@dt100:~/Documents/repositories/azure/Medical-SAS-BackEnd/medical-sas-api$ curl -X PUT "http://localhost:9200/first-index"
{"acknowledged":true,"shards_acknowledged":true,"index":"first-index"}lester@dt100:~/Documents/repositories/azure/Medical-SAS-BackEnd/medical-sas-api$ curl -X POST "http://localhostcurl -X POST "http://localhost:9200/my-index/_doc/1" -H 'Content-Type: application/json' -d '
{
  "name": "John Doe",
  "age": 30
}'
{"_index":"my-index","_type":"_doc","_id":"1","_version":1,"result":"created","_shards":{"total":2,"successful":1,"failed":0},"_seq_no":0,"_primary_term":1}lester@dt100:~/Documents/repositories/azure/Medical-SAS-BackEnd/medical-sas-api$ curl -X POST "http://localhost:9200/my-indexcurl -X POST "http://localhost:9200/first-index/_doc/1" -H 'Content-Type: application/json' -d '
{
  "name": "John Doe",
  "age": 30
}'
{"_index":"first-index","_type":"_doc","_id":"1","_version":1,"result":"created","_shards":{"total":2,"successful":1,"failed":0},"_seq_no":0,"_primary_term":1}lester@dt100:~/Documents/repositories/azure/Medical-SAS-BackEnd/medical-sas-api$ curl -X GET "http://localhost:9200/my-indcurl -X GET "http://localhost:9200/my-index/_search?q=name:John&pretty"
{
  "took" : 14,
  "timed_out" : false,
  "_shards" : {
    "total" : 1,
    "successful" : 1,
    "skipped" : 0,
    "failed" : 0
  },
  "hits" : {
    "total" : {
      "value" : 1,
      "relation" : "eq"
    },
    "max_score" : 0.2876821,
    "hits" : [
      {
        "_index" : "my-index",
        "_type" : "_doc",
        "_id" : "1",
        "_score" : 0.2876821,
        "_source" : {
          "name" : "John Doe",
          "age" : 30
        }
      }
    ]
  }
}

