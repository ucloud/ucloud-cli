package udts

import (
	udtssdk "github.com/ucloud/ucloud-sdk-go/services/udts"
	"github.com/ucloud/ucloud-sdk-go/ucloud/request"
	"github.com/ucloud/ucloud-sdk-go/ucloud/response"
)

// --- CreateUDTSTask (SDK response.Data mistyped; Target lacks SSLSecurity) ---

// targetMySQLNode mirrors the SDK's TargetMySQLNode plus SSLSecurity.
// Fields are declared flat (not embedded) so JSON tags stay at the top level.
type targetMySQLNode struct {
	DataRegion  *string                     `json:"DataRegion,omitempty"`
	Host        *string                     `json:"Host,omitempty"`
	NoBinlog    *bool                       `json:"NoBinlog,omitempty"`
	Password    *string                     `json:"Password,omitempty"`
	Port        *int                        `json:"Port,omitempty"`
	SubnetId    *string                     `json:"SubnetId,omitempty"`
	User        *string                     `json:"User,omitempty"`
	VPCId       *string                     `json:"VPCId,omitempty"`
	SSLSecurity *targetMySQLNodeSSLSecurity `json:"SSLSecurity,omitempty"`
	NoLocks     *bool                       `json:"NoLocks,omitempty"`
	ResourceID  *string                     `json:"ResourceID,omitempty"`
	Zone        *string                     `json:"Zone,omitempty"`
}

type targetMySQLNodeSSLSecurity struct {
	SSLCA   *string `json:"SSLCA,omitempty"`
	SSLCert *string `json:"SSLCert,omitempty"`
	SSLKey  *string `json:"SSLKey,omitempty"`
}

// target extends the SDK's Target with the enriched MySQLNode.
type target struct {
	BandwidthLimit    *int                `json:"BandwidthLimit,omitempty"`
	DataType          *string             `json:"DataType,omitempty"`
	Mode              *string             `json:"Mode,omitempty"`
	MySQLNode         *targetMySQLNode    `json:"MySQLNode,omitempty"`
	MongoNode         *targetMongoNode    `json:"MongoNode,omitempty"`
	RedisNode         *targetRedisNode    `json:"RedisNode,omitempty"`
	TiDBNode          *targetTiDBNode     `json:"TiDBNode,omitempty"`
	CSVNode           *csvNode            `json:"CSVNode,omitempty"`
	DynamodbNode      *dynamodbNode       `json:"DynamodbNode,omitempty"`
	ElasticsearchNode *elasticsearchNode  `json:"ElasticsearchNode,omitempty"`
	KafkaNode         *kafkaNode          `json:"KafkaNode,omitempty"`
	ClickHouseNode    *clickHouseNode     `json:"ClickHouseNode,omitempty"`
	MaxirNode         *maxirNode          `json:"MaxirNode,omitempty"`
	PostgreNode       *postgreNode        `json:"PostgreNode,omitempty"`
	SQLServerNode     *sqlServerNode      `json:"SQLServerNode,omitempty"`
	NWType            *string             `json:"NWType,omitempty"`
}

// --- Source MySQL node (SDK type lacks NoLocks/ResourceID/Zone) ---

// sourceMySQLNode mirrors the SDK's CreateUDTSTaskParamSourceMySQLNode but adds
// NoLocks, ResourceID, Zone (used by bidirectional/UDB scenarios) that the SDK
// request struct omits. Using a custom type ensures --config passthrough doesn't
// drop these fields.
type sourceMySQLNode struct {
	DataRegion    *string                                      `json:"DataRegion,omitempty"`
	Database      *string                                      `json:"Database,omitempty"`
	DupAction     *string                                      `json:"DupAction,omitempty"`
	Host          *string                                      `json:"Host,omitempty"`
	KeepExistData *bool                                        `json:"KeepExistData,omitempty"`
	Password      *string                                      `json:"Password,omitempty"`
	Port          *int                                         `json:"Port,omitempty"`
	QueryData     []udtssdk.CreateUDTSTaskParamSourceMySQLNodeQueryData `json:"QueryData,omitempty"`
	SSLSecurity   *udtssdk.CreateUDTSTaskParamSourceMySQLNodeSSLSecurity `json:"SSLSecurity,omitempty"`
	SubnetId      *string                                      `json:"SubnetId,omitempty"`
	SyncData      *udtssdk.CreateUDTSTaskParamSourceMySQLNodeSyncData `json:"SyncData,omitempty"`
	Table         *string                                      `json:"Table,omitempty"`
	User          *string                                      `json:"User,omitempty"`
	VPCId         *string                                      `json:"VPCId,omitempty"`
	NoLocks       *bool                                        `json:"NoLocks,omitempty"`
	ResourceID    *string                                      `json:"ResourceID,omitempty"`
	Zone          *string                                      `json:"Zone,omitempty"`
}

// --- MongoDB node types (SDK lacks MongoNode entirely) ---

// sourceMongoNode is the source MongoDB node config.
// Per API doc: source has Database/Collection; target does not.
type sourceMongoNode struct {
	Host             *string `json:"Host,omitempty"`
	User             *string `json:"User,omitempty"`
	Password         *string `json:"Password,omitempty"`
	Database         *string `json:"Database,omitempty"`
	Collection       *string `json:"Collection,omitempty"`
	DataRegion       *string `json:"DataRegion,omitempty"`
	VPCId            *string `json:"VPCId,omitempty"`
	SubnetId         *string `json:"SubnetId,omitempty"`
	AuthenticationDB *string `json:"AuthenticationDB,omitempty"`
	Type             *string `json:"Type,omitempty"`
	MongosUrl        *string `json:"MongosUrl,omitempty"`
	MongocsUrl       *string `json:"MongocsUrl,omitempty"`
	MongosUser       *string `json:"MongosUser,omitempty"`
	MongosPwd        *string `json:"MongosPwd,omitempty"`
	MongocsUser      *string `json:"MongocsUser,omitempty"`
	MongocsPwd       *string `json:"MongocsPwd,omitempty"`
	KeepExistData    *bool   `json:"KeepExistData,omitempty"`
	ResourceID       *string `json:"ResourceID,omitempty"`
	Zone             *string `json:"Zone,omitempty"`
}

// targetMongoNode is the target MongoDB node config (no Database/Collection).
type targetMongoNode struct {
	Host             *string `json:"Host,omitempty"`
	User             *string `json:"User,omitempty"`
	Password         *string `json:"Password,omitempty"`
	DataRegion       *string `json:"DataRegion,omitempty"`
	VPCId            *string `json:"VPCId,omitempty"`
	SubnetId         *string `json:"SubnetId,omitempty"`
	AuthenticationDB *string `json:"AuthenticationDB,omitempty"`
	Type             *string `json:"Type,omitempty"`
	MongosUrl        *string `json:"MongosUrl,omitempty"`
	MongocsUrl       *string `json:"MongocsUrl,omitempty"`
	MongosUser       *string `json:"MongosUser,omitempty"`
	MongosPwd        *string `json:"MongosPwd,omitempty"`
	MongocsUser      *string `json:"MongocsUser,omitempty"`
	MongocsPwd       *string `json:"MongocsPwd,omitempty"`
	KeepExistData    *bool   `json:"KeepExistData,omitempty"`
	ResourceID       *string `json:"ResourceID,omitempty"`
	Zone             *string `json:"Zone,omitempty"`
}

// --- Redis node types (SDK request struct lacks RedisNode) ---

// sourceRedisNode is the source Redis node config.
type sourceRedisNode struct {
	Address     *string `json:"Address,omitempty"`
	Password    *string `json:"Password,omitempty"`
	Type        *string `json:"Type,omitempty"`
	IsRump      *string `json:"IsRump,omitempty"`
	DataRegion  *string `json:"DataRegion,omitempty"`
	VPCId       *string `json:"VPCId,omitempty"`
	SubnetId    *string `json:"SubnetId,omitempty"`
	ResourceID  *string `json:"ResourceID,omitempty"`
	Zone        *string `json:"Zone,omitempty"`
}

// targetRedisNode is the target Redis node config (same shape as source).
type targetRedisNode struct {
	Address     *string `json:"Address,omitempty"`
	Password    *string `json:"Password,omitempty"`
	Type        *string `json:"Type,omitempty"`
	IsRump      *string `json:"IsRump,omitempty"`
	DataRegion  *string `json:"DataRegion,omitempty"`
	VPCId       *string `json:"VPCId,omitempty"`
	SubnetId    *string `json:"SubnetId,omitempty"`
	ResourceID  *string `json:"ResourceID,omitempty"`
	Zone        *string `json:"Zone,omitempty"`
}

// --- TiDB node types (SDK request struct lacks TiDBNode) ---

// sourceTiDBNode is the source TiDB node config.
type sourceTiDBNode struct {
	Host       *string `json:"Host,omitempty"`
	Port       *int    `json:"Port,omitempty"`
	User       *string `json:"User,omitempty"`
	Password   *string `json:"Password,omitempty"`
	Database   *string `json:"Database,omitempty"`
	Table      *string `json:"Table,omitempty"`
	VPCId      *string `json:"VPCId,omitempty"`
	SubnetId   *string `json:"SubnetId,omitempty"`
	DataRegion *string `json:"DataRegion,omitempty"`
}

// targetTiDBNode is the target TiDB node config (no Table).
type targetTiDBNode struct {
	Host              *string `json:"Host,omitempty"`
	Port              *int    `json:"Port,omitempty"`
	User              *string `json:"User,omitempty"`
	Password          *string `json:"Password,omitempty"`
	Database          *string `json:"Database,omitempty"`
	VPCId             *string `json:"VPCId,omitempty"`
	SubnetId          *string `json:"SubnetId,omitempty"`
	DataRegion        *string `json:"DataRegion,omitempty"`
	MySQLAutoIncrement *string `json:"MySQLAutoIncrement,omitempty"`
}

// --- Other node types (SDK request struct lacks them; --config only) ---
// These mirror the API/console field names so --config JSON passes through
// without loss. Source and Target share the same struct; the encoder skips
// nil/empty fields, so unused fields on either side are omitted.

type csvNode struct {
	URL           *string      `json:"URL,omitempty"`
	DupAction     *string      `json:"DupAction,omitempty"`
	KeepExistData *bool        `json:"KeepExistData,omitempty"`
	Columns       *string      `json:"Columns,omitempty"`
	UpdatePolicy  []policyData `json:"UpdatePolicy,omitempty"`
	SetPolicy     []policyData `json:"SetPolicy,omitempty"`
}

// policyData mirrors the API's PolicyData (used by CSV DupAction=update).
type policyData struct {
	Column string `json:"Column"`
	Data   string `json:"Data"`
	Type   string `json:"Type"`
}

type dynamodbNode struct {
	AccessKey        *string `json:"AccessKey,omitempty"`
	AccessSecretKey  *string `json:"AccessSecretKey,omitempty"`
	SessionToken     *string `json:"SessionToken,omitempty"`
	SourceEndpointURL *string `json:"SourceEndpointURL,omitempty"`
	Region           *string `json:"Region,omitempty"`
}

type elasticsearchNode struct {
	VPCId        *string `json:"VPCId,omitempty"`
	SubnetId     *string `json:"SubnetId,omitempty"`
	DataRegion   *string `json:"DataRegion,omitempty"`
	Password     *string `json:"Password,omitempty"`
	User         *string `json:"User,omitempty"`
	URL          *string `json:"URL,omitempty"`
	KeepTarget   *bool   `json:"KeepTarget,omitempty"`
	ShardCount   *int    `json:"ShardCount,omitempty"`
	ReplicaCount *int    `json:"ReplicaCount,omitempty"`
}

type kafkaNode struct {
	VPCId             *string `json:"VPCId,omitempty"`
	SubnetId          *string `json:"SubnetId,omitempty"`
	DataRegion        *string `json:"DataRegion,omitempty"`
	BrokerServers     *string `json:"BrokerServers,omitempty"`
	TopicPrefix       *string `json:"TopicPrefix,omitempty"`
	TopicPartitionNums *int   `json:"TopicPartitionNums,omitempty"`
}

type clickHouseNode struct {
	VPCId          *string `json:"VPCId,omitempty"`
	SubnetId       *string `json:"SubnetId,omitempty"`
	DataRegion     *string `json:"DataRegion,omitempty"`
	TCPAddress     *string `json:"TCPAddress,omitempty"`
	HTTPAddress    *string `json:"HTTPAddress,omitempty"`
	Password       *string `json:"Password,omitempty"`
	User           *string `json:"User,omitempty"`
	CreateTableMode *string `json:"CreateTableMode,omitempty"`
	TableEngine    *string `json:"TableEngine,omitempty"`
}

type maxirNode struct {
	VPCId      *string `json:"VPCId,omitempty"`
	SubnetId   *string `json:"SubnetId,omitempty"`
	DataRegion *string `json:"DataRegion,omitempty"`
	Host       *string `json:"Host,omitempty"`
	Port       *int    `json:"Port,omitempty"`
	User       *string `json:"User,omitempty"`
	Password   *string `json:"Password,omitempty"`
	Database   *string `json:"Database,omitempty"`
}

type postgreNode struct {
	Host       *string `json:"Host,omitempty"`
	Port       *int    `json:"Port,omitempty"`
	User       *string `json:"User,omitempty"`
	Password   *string `json:"Password,omitempty"`
	Database   *string `json:"Database,omitempty"`
	VPCId      *string `json:"VPCId,omitempty"`
	SubnetId   *string `json:"SubnetId,omitempty"`
	DataRegion *string `json:"DataRegion,omitempty"`
}

type sqlServerNode struct {
	Host       *string `json:"Host,omitempty"`
	Port       *int    `json:"Port,omitempty"`
	User       *string `json:"User,omitempty"`
	Password   *string `json:"Password,omitempty"`
	Database   *string `json:"Database,omitempty"`
	VPCId      *string `json:"VPCId,omitempty"`
	SubnetId   *string `json:"SubnetId,omitempty"`
	DataRegion *string `json:"DataRegion,omitempty"`
}

// sourceParam mirrors the SDK's CreateUDTSTaskParamSource but adds MongoNode,
// RedisNode, TiDBNode (with flat flags), plus node structs for all other types
// (udw/csv/ufile/oracle/dynamodb/es/kafka/clickhouse/maxir/postgre/sqlserver/
// udb/udb-mysql) that are passed through via --config only.
type sourceParam struct {
	BandwidthLimit *int                                        `json:"BandwidthLimit,omitempty"`
	DataType       *string                                     `json:"DataType,omitempty"`
	Mode           *string                                     `json:"Mode,omitempty"`
	MySQLNode      *sourceMySQLNode                            `json:"MySQLNode,omitempty"`
	MongoNode      *sourceMongoNode                            `json:"MongoNode,omitempty"`
	RedisNode      *sourceRedisNode                            `json:"RedisNode,omitempty"`
	TiDBNode       *sourceTiDBNode                             `json:"TiDBNode,omitempty"`
	CSVNode        *csvNode                                    `json:"CSVNode,omitempty"`
	DynamodbNode   *dynamodbNode                               `json:"DynamodbNode,omitempty"`
	ElasticsearchNode *elasticsearchNode                       `json:"ElasticsearchNode,omitempty"`
	KafkaNode      *kafkaNode                                  `json:"KafkaNode,omitempty"`
	ClickHouseNode *clickHouseNode                             `json:"ClickHouseNode,omitempty"`
	MaxirNode      *maxirNode                                  `json:"MaxirNode,omitempty"`
	PostgreNode    *postgreNode                                `json:"PostgreNode,omitempty"`
	SQLServerNode  *sqlServerNode                              `json:"SQLServerNode,omitempty"`
	NWType         *string                                     `json:"NWType,omitempty"`
	ServiceType    *string                                     `json:"ServiceType,omitempty"`
}

// createUDTSTaskRequest is the request schema for CreateUDTSTask.
// It mirrors the SDK request but uses a custom Target with SSLSecurity.
type createUDTSTaskRequest struct {
	request.CommonBase
	ChargeType     *string                             `json:"ChargeType,omitempty"`
	CouponId       *string                             `json:"CouponId,omitempty"`
	IsUnidirection *string                             `json:"IsUnidirection,omitempty"`
	MaxRetryCount  *string                             `json:"MaxRetryCount,omitempty"`
	Name           *string                             `json:"Name,omitempty"`
	Quantity       *int                                `json:"Quantity,omitempty"`
	Query          *string                             `json:"Query,omitempty"`
	Remark         *string                             `json:"Remark,omitempty"`
	Source         []sourceParam `json:"Source,omitempty"`
	Target         *target       `json:"Target,omitempty"`
	Type           *string       `json:"Type,omitempty"`
}

// createUDTSTaskResData matches the API doc's CreateUDTSTaskResData.
type createUDTSTaskResData struct {
	TaskId string `json:"TaskId"`
}

// createUDTSTaskResponse matches the API doc's CreateUDTSTask response.
type createUDTSTaskResponse struct {
	response.CommonBase
	Data   createUDTSTaskResData `json:"Data"`
	TaskId []string              `json:"TaskId"`
}

func (r *createUDTSTaskResponse) taskID() string {
	if r.Data.TaskId != "" {
		return r.Data.TaskId
	}
	if len(r.TaskId) > 0 {
		return r.TaskId[0]
	}
	return ""
}

func createUDTSTask(client *udtssdk.UDTSClient, req *createUDTSTaskRequest) (*createUDTSTaskResponse, error) {
	var resp createUDTSTaskResponse
	if err := client.InvokeAction("CreateUDTSTask", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// --- DeleteUDTSTask (no typed SDK method) ---

// deleteUDTSTaskRequest is the request schema for the DeleteUDTSTask action.
type deleteUDTSTaskRequest struct {
	request.CommonBase
	TaskId *string `json:"TaskId,omitempty"`
	Type   *string `json:"Type,omitempty"`
}

// deleteUDTSTaskResponse is the response schema for the DeleteUDTSTask action.
type deleteUDTSTaskResponse struct {
	response.CommonBase
}

// deleteUDTSTask calls the DeleteUDTSTask action via InvokeAction.
func deleteUDTSTask(client *udtssdk.UDTSClient, req *deleteUDTSTaskRequest) (*deleteUDTSTaskResponse, error) {
	var resp deleteUDTSTaskResponse
	if err := client.InvokeAction("DeleteUDTSTask", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// --- CreateUDTSPrecheckTask (no typed SDK method) ---

// createUDTSPrecheckTaskRequest is the request schema for CreateUDTSPrecheckTask.
// Source/Target reuse the SDK's CreateUDTSTaskParam* types (same shape).
type createUDTSPrecheckTaskRequest struct {
	request.CommonBase
	Name          *string                             `json:"Name,omitempty"`
	Type          *string                             `json:"Type,omitempty"`
	MaxRetryCount *string                             `json:"MaxRetryCount,omitempty"`
	Remark        *string                             `json:"Remark,omitempty"`
	Source        []sourceParam `json:"Source,omitempty"`
	Target        *target       `json:"Target,omitempty"`
}

// createUDTSPrecheckTaskResponse holds the returned precheck TaskID(s).
type createUDTSPrecheckTaskResponse struct {
	response.CommonBase
	TaskID []string `json:"TaskID"`
}

// createUDTSPrecheckTask calls CreateUDTSPrecheckTask via InvokeAction.
func createUDTSPrecheckTask(client *udtssdk.UDTSClient, req *createUDTSPrecheckTaskRequest) (*createUDTSPrecheckTaskResponse, error) {
	var resp createUDTSPrecheckTaskResponse
	if err := client.InvokeAction("CreateUDTSPrecheckTask", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// --- GetUDTSTaskConfigure (SDK response Source lacks MongoNode) ---

// configRedisNode holds the Redis node config from GetUDTSTaskConfigure.
// Uses bool for IsRump (API returns bool), unlike the SDK's string type.
type configRedisNode struct {
	Address     string `json:"Address"`
	Password    string `json:"Password"`
	Type        string `json:"Type"`
	IsRump      bool   `json:"IsRump"`
	DataRegion  string `json:"DataRegion"`
	VPCId       string `json:"VPCId"`
	SubnetId    string `json:"SubnetId"`
	ResourceID  string `json:"ResourceID"`
	Zone        string `json:"Zone"`
}

// configSourceNode mirrors the SDK's Source but adds MongoNode and all other
// node types the SDK response model lacks, so GetUDTSTaskConfigure doesn't
// silently drop them during JSON deserialization.
type configSourceNode struct {
	BandwidthLimit    int                   `json:"BandwidthLimit"`
	CSVNode           udtssdk.CSVNode       `json:"CSVNode"`
	DataType          string                `json:"DataType"`
	IsDedicatedLine   bool                  `json:"IsDedicatedLine"`
	MySQLNode         udtssdk.MySQLNode     `json:"MySQLNode"`
	MongoNode         configMongoNode       `json:"MongoNode"`
	NWType            string                `json:"NWType"`
	RedisNode         configRedisNode      `json:"RedisNode"`
	TiDBNode          udtssdk.TiDBNode      `json:"TiDBNode"`
	DynamodbNode      configDynamodbNode    `json:"DynamodbNode"`
	ElasticsearchNode configEsNode          `json:"ElasticsearchNode"`
	KafkaNode         configKafkaNode       `json:"KafkaNode"`
	ClickHouseNode    configClickHouseNode  `json:"ClickHouseNode"`
	MaxirNode         configMaxirNode       `json:"MaxirNode"`
	PostgreNode       configPostgreNode     `json:"PostgreNode"`
	SQLServerNode     configSQLServerNode   `json:"SQLServerNode"`
}

// configDynamodbNode holds the DynamoDB node config from GetUDTSTaskConfigure.
type configDynamodbNode struct {
	AccessKey         string `json:"AccessKey"`
	AccessSecretKey   string `json:"AccessSecretKey"`
	SessionToken      string `json:"SessionToken"`
	SourceEndpointURL string `json:"SourceEndpointURL"`
	Region            string `json:"Region"`
}

// configEsNode holds the Elasticsearch node config.
type configEsNode struct {
	VPCId        string `json:"VPCId"`
	SubnetId     string `json:"SubnetId"`
	DataRegion   string `json:"DataRegion"`
	Password     string `json:"Password"`
	User         string `json:"User"`
	URL          string `json:"URL"`
	KeepTarget   bool   `json:"KeepTarget"`
	ShardCount   int    `json:"ShardCount"`
	ReplicaCount int    `json:"ReplicaCount"`
}

// configKafkaNode holds the Kafka node config.
type configKafkaNode struct {
	VPCId              string `json:"VPCId"`
	SubnetId           string `json:"SubnetId"`
	DataRegion         string `json:"DataRegion"`
	BrokerServers      string `json:"BrokerServers"`
	TopicPrefix        string `json:"TopicPrefix"`
	TopicPartitionNums int    `json:"TopicPartitionNums"`
}

// configClickHouseNode holds the ClickHouse node config.
type configClickHouseNode struct {
	VPCId           string `json:"VPCId"`
	SubnetId        string `json:"SubnetId"`
	DataRegion      string `json:"DataRegion"`
	TCPAddress      string `json:"TCPAddress"`
	HTTPAddress     string `json:"HTTPAddress"`
	Password        string `json:"Password"`
	User            string `json:"User"`
	CreateTableMode string `json:"CreateTableMode"`
	TableEngine     string `json:"TableEngine"`
}

// configMaxirNode holds the Maxir node config.
type configMaxirNode struct {
	VPCId      string `json:"VPCId"`
	SubnetId   string `json:"SubnetId"`
	DataRegion string `json:"DataRegion"`
	Host       string `json:"Host"`
	Port       int    `json:"Port"`
	User       string `json:"User"`
	Password   string `json:"Password"`
	Database   string `json:"Database"`
}

// configPostgreNode holds the PostgreSQL node config.
type configPostgreNode struct {
	Host       string `json:"Host"`
	Port       int    `json:"Port"`
	User       string `json:"User"`
	Password   string `json:"Password"`
	Database   string `json:"Database"`
	VPCId      string `json:"VPCId"`
	SubnetId   string `json:"SubnetId"`
	DataRegion string `json:"DataRegion"`
}

// configSQLServerNode holds the SQLServer node config.
type configSQLServerNode struct {
	Host       string `json:"Host"`
	Port       int    `json:"Port"`
	User       string `json:"User"`
	Password   string `json:"Password"`
	Database   string `json:"Database"`
	VPCId      string `json:"VPCId"`
	SubnetId   string `json:"SubnetId"`
	DataRegion string `json:"DataRegion"`
}

// configMongoNode holds the MongoDB node config from GetUDTSTaskConfigure.
// Source and Target use the same shape (Target just leaves Database/Collection empty).
type configMongoNode struct {
	Host             string `json:"Host"`
	User             string `json:"User"`
	Password         string `json:"Password"`
	Database         string `json:"Database"`
	Collection       string `json:"Collection"`
	DataRegion       string `json:"DataRegion"`
	VPCId            string `json:"VPCId"`
	SubnetId         string `json:"SubnetId"`
	AuthenticationDB string `json:"AuthenticationDB"`
}

// configData mirrors the SDK's ConfigData but uses configSourceNode (with MongoNode).
type configData struct {
	MaxRetryCount int              `json:"MaxRetryCount"`
	Name          string           `json:"Name"`
	Source        configSourceNode `json:"Source"`
	Target        configSourceNode `json:"Target"`
	TaskId        string           `json:"TaskId"`
	Type          string           `json:"Type"`
}

// getUDTSTaskConfigureResponse holds the task configuration.
type getUDTSTaskConfigureResponse struct {
	response.CommonBase
	Data configData `json:"Data"`
}

// getUDTSTaskConfigure calls GetUDTSTaskConfigure via InvokeAction, using a
// custom response type that preserves MongoNode (the SDK's Source lacks it).
func getUDTSTaskConfigure(client *udtssdk.UDTSClient, req *udtssdk.GetUDTSTaskConfigureRequest) (*getUDTSTaskConfigureResponse, error) {
	var resp getUDTSTaskConfigureResponse
	if err := client.InvokeAction("GetUDTSTaskConfigure", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// --- GetUDTSPrecheckTask (no typed SDK method) ---

// getUDTSPrecheckTaskRequest is the request schema for GetUDTSPrecheckTask.
type getUDTSPrecheckTaskRequest struct {
	request.CommonBase
	TaskId *string `json:"TaskId,omitempty"`
	Type   *string `json:"Type,omitempty"`
}

// precheckResultItem matches the API doc's CheckResultItem.
type precheckResultItem struct {
	Type        string `json:"Type"`
	State       string `json:"State"`
	ErrMessage  string `json:"ErrMessage"`
	Instruction string `json:"Instruction"`
	IsTarget    bool   `json:"IsTarget"`
}

// precheckResultData matches the API doc's CheckResult.
type precheckResultData struct {
	State              string               `json:"State"`
	PrecheckResultItem []precheckResultItem `json:"PrecheckResultItem"`
}

// getUDTSPrecheckTaskResponse holds the precheck result.
type getUDTSPrecheckTaskResponse struct {
	response.CommonBase
	Data precheckResultData `json:"Data"`
}

// getUDTSPrecheckTask calls GetUDTSPrecheckTask via InvokeAction.
func getUDTSPrecheckTask(client *udtssdk.UDTSClient, req *getUDTSPrecheckTaskRequest) (*getUDTSPrecheckTaskResponse, error) {
	var resp getUDTSPrecheckTaskResponse
	if err := client.InvokeAction("GetUDTSPrecheckTask", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
