package udts

import (
	"fmt"

	"github.com/spf13/cobra"

	udtssdk "github.com/ucloud/ucloud-sdk-go/services/udts"
	sdk "github.com/ucloud/ucloud-sdk-go/ucloud"

	"github.com/ucloud/ucloud-cli/pkg/cli"
	"github.com/ucloud/ucloud-cli/pkg/command"
)

func newDescribe(ctx *cli.Context) *cobra.Command {
	client := cli.NewServiceClient(ctx, udtssdk.NewClient)
	req := client.NewGetUDTSTaskConfigureRequest()

	var taskId string

	cmd := &cobra.Command{
		Use:   "describe",
		Short: "Show the configuration of a UDTS task",
		Long:  "Show the full source/target configuration of a UDTS task by task ID.",
		Run: func(c *cobra.Command, args []string) {
			req.TaskId = sdk.String(ctx.PickResourceID(taskId))
			resp, err := getUDTSTaskConfigure(client, req)
			if err != nil {
				ctx.HandleError(err)
				return
			}
			d := resp.Data
			rows := []cli.DescribeRow{
				{Attribute: "TaskId", Content: d.TaskId},
				{Attribute: "Name", Content: orDash(d.Name)},
				{Attribute: "Type", Content: orDash(d.Type)},
				{Attribute: "MaxRetryCount", Content: fmt.Sprintf("%d", d.MaxRetryCount)},
			}
			rows = append(rows, sourceRows("Source", d.Source)...)
			rows = append(rows, sourceRows("Target", d.Target)...)
			ctx.PrintList(rows)
		},
	}

	flags := cmd.Flags()
	flags.SortFlags = false

	flags.StringVar(&taskId, resourceIDFlag, "", "Required. Task ID of the UDTS task.")

	ctx.BindRegion(cmd, req)
	ctx.BindProjectID(cmd, req)

	cmd.MarkFlagRequired(resourceIDFlag)
	command.SetCompletion(cmd, resourceIDFlag, func() []string {
		return listTaskIDs(ctx, nil, derefStr(req.Region), derefStr(req.ProjectId))
	})

	return cmd
}

// sourceRows flattens a configSourceNode (used for both Source and Target in
// ConfigData) into DescribeRow pairs, prefixed by label ("Source" or "Target").
// Only fields relevant to the node's DataType are emitted.
func sourceRows(label string, s configSourceNode) []cli.DescribeRow {
	rows := []cli.DescribeRow{
		{Attribute: label + ".DataType", Content: orDash(s.DataType)},
		{Attribute: label + ".NWType", Content: orDash(s.NWType)},
		{Attribute: label + ".BandwidthLimit", Content: fmt.Sprintf("%d", s.BandwidthLimit)},
	}
	switch s.DataType {
	case "mysql":
		n := s.MySQLNode
		rows = append(rows,
			cli.DescribeRow{Attribute: label + ".Host", Content: orDash(n.Host)},
			cli.DescribeRow{Attribute: label + ".Port", Content: fmt.Sprintf("%d", n.Port)},
			cli.DescribeRow{Attribute: label + ".User", Content: orDash(n.User)},
			cli.DescribeRow{Attribute: label + ".Database", Content: orDash(n.DataBase)},
			cli.DescribeRow{Attribute: label + ".Table", Content: orDash(n.Table)},
			cli.DescribeRow{Attribute: label + ".VPCId", Content: orDash(n.VPCId)},
			cli.DescribeRow{Attribute: label + ".SubnetId", Content: orDash(n.SubnetId)},
			cli.DescribeRow{Attribute: label + ".DataRegion", Content: orDash(n.DataRegion)},
			cli.DescribeRow{Attribute: label + ".BinlogName", Content: orDash(n.SyncData.BinlogName)},
			cli.DescribeRow{Attribute: label + ".BinlogPos", Content: fmt.Sprintf("%d", n.SyncData.BinlogPos)},
			cli.DescribeRow{Attribute: label + ".BinlogGTID", Content: orDash(n.SyncData.BinlogGTID)},
		)
	case "mongo":
		n := s.MongoNode
		rows = append(rows,
			cli.DescribeRow{Attribute: label + ".Host", Content: orDash(n.Host)},
			cli.DescribeRow{Attribute: label + ".User", Content: orDash(n.User)},
			cli.DescribeRow{Attribute: label + ".Database", Content: orDash(n.Database)},
			cli.DescribeRow{Attribute: label + ".Collection", Content: orDash(n.Collection)},
			cli.DescribeRow{Attribute: label + ".AuthenticationDB", Content: orDash(n.AuthenticationDB)},
			cli.DescribeRow{Attribute: label + ".VPCId", Content: orDash(n.VPCId)},
			cli.DescribeRow{Attribute: label + ".SubnetId", Content: orDash(n.SubnetId)},
			cli.DescribeRow{Attribute: label + ".DataRegion", Content: orDash(n.DataRegion)},
		)
	case "tidb":
		n := s.TiDBNode
		rows = append(rows,
			cli.DescribeRow{Attribute: label + ".Host", Content: orDash(n.Host)},
			cli.DescribeRow{Attribute: label + ".Port", Content: fmt.Sprintf("%d", n.Port)},
			cli.DescribeRow{Attribute: label + ".User", Content: orDash(n.User)},
			cli.DescribeRow{Attribute: label + ".Database", Content: orDash(n.DataBase)},
			cli.DescribeRow{Attribute: label + ".Table", Content: orDash(n.Table)},
			cli.DescribeRow{Attribute: label + ".VPCId", Content: orDash(n.VPCId)},
			cli.DescribeRow{Attribute: label + ".SubnetId", Content: orDash(n.SubnetId)},
			cli.DescribeRow{Attribute: label + ".DataRegion", Content: orDash(n.DataRegion)},
		)
	case "redis":
		n := s.RedisNode
		rows = append(rows,
			cli.DescribeRow{Attribute: label + ".Address", Content: orDash(n.Address)},
			cli.DescribeRow{Attribute: label + ".Password", Content: orDash(n.Password)},
			cli.DescribeRow{Attribute: label + ".Type", Content: orDash(n.Type)},
			cli.DescribeRow{Attribute: label + ".IsRump", Content: fmt.Sprintf("%v", n.IsRump)},
			cli.DescribeRow{Attribute: label + ".DataRegion", Content: orDash(n.DataRegion)},
			cli.DescribeRow{Attribute: label + ".VPCId", Content: orDash(n.VPCId)},
			cli.DescribeRow{Attribute: label + ".SubnetId", Content: orDash(n.SubnetId)},
		)
	case "csv":
		n := s.CSVNode
		rows = append(rows,
			cli.DescribeRow{Attribute: label + ".URL", Content: orDash(n.URL)},
			cli.DescribeRow{Attribute: label + ".DupAction", Content: orDash(n.DupAction)},
			cli.DescribeRow{Attribute: label + ".KeepExistData", Content: fmt.Sprintf("%v", n.KeepExistData)},
			cli.DescribeRow{Attribute: label + ".Columns", Content: orDash(n.Columns)},
		)
	case "dynamodb":
		n := s.DynamodbNode
		rows = append(rows,
			cli.DescribeRow{Attribute: label + ".AccessKey", Content: orDash(n.AccessKey)},
			cli.DescribeRow{Attribute: label + ".AccessSecretKey", Content: orDash(n.AccessSecretKey)},
			cli.DescribeRow{Attribute: label + ".SessionToken", Content: orDash(n.SessionToken)},
			cli.DescribeRow{Attribute: label + ".SourceEndpointURL", Content: orDash(n.SourceEndpointURL)},
			cli.DescribeRow{Attribute: label + ".Region", Content: orDash(n.Region)},
		)
	case "es":
		n := s.ElasticsearchNode
		rows = append(rows,
			cli.DescribeRow{Attribute: label + ".URL", Content: orDash(n.URL)},
			cli.DescribeRow{Attribute: label + ".User", Content: orDash(n.User)},
			cli.DescribeRow{Attribute: label + ".VPCId", Content: orDash(n.VPCId)},
			cli.DescribeRow{Attribute: label + ".SubnetId", Content: orDash(n.SubnetId)},
			cli.DescribeRow{Attribute: label + ".DataRegion", Content: orDash(n.DataRegion)},
			cli.DescribeRow{Attribute: label + ".ShardCount", Content: fmt.Sprintf("%d", n.ShardCount)},
			cli.DescribeRow{Attribute: label + ".ReplicaCount", Content: fmt.Sprintf("%d", n.ReplicaCount)},
		)
	case "kafka":
		n := s.KafkaNode
		rows = append(rows,
			cli.DescribeRow{Attribute: label + ".BrokerServers", Content: orDash(n.BrokerServers)},
			cli.DescribeRow{Attribute: label + ".TopicPrefix", Content: orDash(n.TopicPrefix)},
			cli.DescribeRow{Attribute: label + ".TopicPartitionNums", Content: fmt.Sprintf("%d", n.TopicPartitionNums)},
			cli.DescribeRow{Attribute: label + ".VPCId", Content: orDash(n.VPCId)},
			cli.DescribeRow{Attribute: label + ".SubnetId", Content: orDash(n.SubnetId)},
			cli.DescribeRow{Attribute: label + ".DataRegion", Content: orDash(n.DataRegion)},
		)
	case "clickhouse":
		n := s.ClickHouseNode
		rows = append(rows,
			cli.DescribeRow{Attribute: label + ".TCPAddress", Content: orDash(n.TCPAddress)},
			cli.DescribeRow{Attribute: label + ".HTTPAddress", Content: orDash(n.HTTPAddress)},
			cli.DescribeRow{Attribute: label + ".User", Content: orDash(n.User)},
			cli.DescribeRow{Attribute: label + ".VPCId", Content: orDash(n.VPCId)},
			cli.DescribeRow{Attribute: label + ".SubnetId", Content: orDash(n.SubnetId)},
			cli.DescribeRow{Attribute: label + ".DataRegion", Content: orDash(n.DataRegion)},
			cli.DescribeRow{Attribute: label + ".CreateTableMode", Content: orDash(n.CreateTableMode)},
			cli.DescribeRow{Attribute: label + ".TableEngine", Content: orDash(n.TableEngine)},
		)
	case "maxir":
		n := s.MaxirNode
		rows = append(rows,
			cli.DescribeRow{Attribute: label + ".Host", Content: orDash(n.Host)},
			cli.DescribeRow{Attribute: label + ".Port", Content: fmt.Sprintf("%d", n.Port)},
			cli.DescribeRow{Attribute: label + ".User", Content: orDash(n.User)},
			cli.DescribeRow{Attribute: label + ".Database", Content: orDash(n.Database)},
			cli.DescribeRow{Attribute: label + ".VPCId", Content: orDash(n.VPCId)},
			cli.DescribeRow{Attribute: label + ".SubnetId", Content: orDash(n.SubnetId)},
			cli.DescribeRow{Attribute: label + ".DataRegion", Content: orDash(n.DataRegion)},
		)
	case "postgre":
		n := s.PostgreNode
		rows = append(rows,
			cli.DescribeRow{Attribute: label + ".Host", Content: orDash(n.Host)},
			cli.DescribeRow{Attribute: label + ".Port", Content: fmt.Sprintf("%d", n.Port)},
			cli.DescribeRow{Attribute: label + ".User", Content: orDash(n.User)},
			cli.DescribeRow{Attribute: label + ".Database", Content: orDash(n.Database)},
			cli.DescribeRow{Attribute: label + ".VPCId", Content: orDash(n.VPCId)},
			cli.DescribeRow{Attribute: label + ".SubnetId", Content: orDash(n.SubnetId)},
			cli.DescribeRow{Attribute: label + ".DataRegion", Content: orDash(n.DataRegion)},
		)
	case "sqlserver":
		n := s.SQLServerNode
		rows = append(rows,
			cli.DescribeRow{Attribute: label + ".Host", Content: orDash(n.Host)},
			cli.DescribeRow{Attribute: label + ".Port", Content: fmt.Sprintf("%d", n.Port)},
			cli.DescribeRow{Attribute: label + ".User", Content: orDash(n.User)},
			cli.DescribeRow{Attribute: label + ".Database", Content: orDash(n.Database)},
			cli.DescribeRow{Attribute: label + ".VPCId", Content: orDash(n.VPCId)},
			cli.DescribeRow{Attribute: label + ".SubnetId", Content: orDash(n.SubnetId)},
			cli.DescribeRow{Attribute: label + ".DataRegion", Content: orDash(n.DataRegion)},
		)
	}
	return rows
}
