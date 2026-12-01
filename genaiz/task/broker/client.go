package broker

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/awnumar/memguard"
	"github.com/spf13/cast"
	"resty.dev/v3"

	"genaiz.com/genaiz-lib/lang/intz"
	"genaiz.com/genaiz-lib/lang/mapz"
	"genaiz.com/genaiz-lib/lang/panicz"
	"genaiz.com/genaiz-lib/lang/secretz"
	"genaiz.com/genaiz-lib/lang/slicez"
	"genaiz.com/genaiz-lib/lang/stringz"
	"genaiz.com/genaiz/task"
	"genaiz.com/genaiz/task/shared"
	"genaiz.com/genaiz/version/env"
)

const (
	defaultCookieName     = "genaiz_token"
	defaultExpiryMinutes  = 5 * 24 * 60
	defaultTimeoutSeconds = 30

	apiPrefix1        path    = "com.genaiz.broker"
	apiVersion1       version = "v1"
	pathDataLink      path    = "datalink"
	pathDataSet       path    = "dataset"
	pathDataSetFile   path    = "dataset/file"
	pathDataSource    path    = "datasource"
	pathDataStore     path    = "datastore"
	pathFunction      path    = "sf"
	pathOemSolution   path    = "oem/solution"
	pathOidcDevice    path    = "oidc/device"
	pathOidcToken     path    = "oidc/token"
	pathRun           path    = "run"
	pathSession       path    = "user/session"
	pathSolution      path    = "solution"
	pathWorkspace     path    = "workspace"
	pathWorkspaceFlow path    = "workspace/flow"
	pathWorkspaceNode path    = "workspace/flow/node"
)

var (
	errorBadRequest         = task.NewRequestError("bad broker request", 400)
	errorDatalinkUnknown    = task.NewRequestError("datalink is unknown to the broker", 404)
	errorDisallowedProtocol = task.NewRequestError("broker protocol is not allowed", 505)
	errorDisconnected       = task.NewRequestError("broker connection timed out", 0)
	errorForbidden          = task.NewRequestError("broker refused the request", 403)
	errorInternal           = task.NewRequestError("broker request crashed internally", 500)
	errorInvalidHost        = task.NewRequestError("invalid host address", 410)
	errorNoAuth             = task.NewRequestError("client not authenticated", 401)
	errorNotFound           = task.NewRequestError("broker did not find the entity", 404)
	errorNoResponse         = task.NewRequestError("client expected a response, but got none", 0)
	errorNoPath             = task.NewRequestError("broker path is not available", 501)
	errorNoToken            = task.NewRequestError("could not read token from cookie", 500)
	errorSessionExpired     = task.NewRequestError("broker session is expired", 401)
	errorUnauthorized       = task.NewRequestError("unauthorized, please login", 401)

	errorWorkspaceFlowSlicesInvalid = task.NewRequestError("workspace flow slices provided are invalid", 501)

	clientByHost = map[string]Client{}
	clientErrors = map[int]error{
		0:   errorDisconnected,
		400: errorBadRequest,
		401: errorUnauthorized,
		403: errorForbidden,
		404: errorNotFound,
		410: errorInvalidHost,
		500: errorInternal,
		501: errorNoPath,
		505: errorDisallowedProtocol,
	}
	clientFactory = NewClientFactory()
)

type path string

type version string

type Client interface {
	CreateDataSet(*DataSet) (*DataSet, error)

	CreateDataSetUrl() string

	CreateDataSource(*DataLinkInstance, map[string]string) (*DataLinkInstance, error)

	CreateDataSourceUrl() string

	CreateDataStore(*DataLinkInstance, map[string]string) (*DataLinkInstance, error)

	CreateDataStoreUrl() string

	CreateWorkspace(*Workspace) (*Workspace, error)

	CreateWorkspaceUrl() string

	CreateWorkspaceFlow(int64, int64, string, string) (*WorkspaceFlow, error)

	CreateWorkspaceFlowUrl() string

	CreateWorkspaceRun(int64, string, bool) (*WorkspaceRun, error)

	CreateWorkspaceRunUrl() string

	ExportDataLink(string, string, string, string) (*DataLink, error)

	FindDataLink(string, string, string) (*DataLink, error)

	FindSolution(string, string, string) (*Solution, error)

	FindSolutionUrl() string

	GetAuthToken() string

	GetExpiry() int

	GetFunction(int64) (*Function, error)

	GetFunctionUrl() string

	GetHostAddr() string

	GetNode(int64) (*WorkspaceNode, error)

	GetNodeUrl() string

	GetSolution(int64) (*Solution, error)

	GetSolutionUrl() string

	GetTimeout() int

	GetUserId() int

	InspectNode(int64) (*WorkspaceNode, error)

	InspectNodeUrl() string

	ListDataLinks(string, string, int) ([]DataLink, error)

	ListDataLinksUrl() string

	ListDataSetFiles(int64, string) ([]DataSetFile, error)

	ListDataSetFilesUrl() string

	ListDataSources() ([]DataLinkInstance, error)

	ListDataSourcesUrl() string

	ListDataStores() ([]DataLinkInstance, error)

	ListDataStoresUrl() string

	ListSolutions(string) ([]Solution, error)

	ListSolutionsUrl() string

	ListWorkspaceFlows(int64, int, int) ([]WorkspaceFlow, error)

	ListWorkspaceFlowsUrl() string

	ListWorkspaceNodes(int64) ([]WorkspaceNode, error)

	ListWorkspaceNodesUrl() string

	ListWorkspaceRuns(int64, int, int) ([]WorkspaceRun, error)

	ListWorkspaceRunsUrl() string

	ListWorkspaces(int, int) ([]Workspace, error)

	ListWorkspacesUrl() string

	Login(string, *memguard.Enclave) (*AuthSession, error)

	LoginUrl() string

	Logout(string) error

	LogoutUrl() string

	OidcDeviceCode(string, *DeviceClient) (*DeviceAuth, error)

	OidcDeviceUrl() (string, error)

	OidcTokenCreate(string, string, *DeviceClient) (string, error)

	OidcTokenSession(string, string) (*AuthSession, error)

	OidcTokenUrl() (string, error)

	ProvisionFunction(*Function, map[string]any) (*shared.Identity, error)

	ProvisionFunctionUrl() string

	PublishDataLink(*DataLink) (*DataLink, error)

	PublishFunction(*shared.Identity) (*Function, error)

	PublishFunctionUrl() string

	PublishSolution(*Solution) (*Solution, error)

	PublishSolutionUrl() string

	ReadWorkspaceFlow(int64) (*WorkspaceFlow, error)

	ReadWorkspaceFlowUrl() string

	Session() (*Session, error)

	SessionUrl() string

	SessionValid(*Session) bool

	StartWorkspaceRun(int64) (*WorkspaceRun, error)

	StartWorkspaceRunUrl() string

	UpdateDataSource(*DataLinkInstance, map[string]string) (*DataLinkInstance, error)

	UpdateDataSourceUrl() string

	UpdateDataStore(*DataLinkInstance, map[string]string) (*DataLinkInstance, error)

	UpdateDataStoreUrl() string

	UpdateFlowStatus(int64) (*WorkspaceFlow, error)

	UpdateFlowStatusUrl() string

	UpdateNode(*WorkspaceNode) (*WorkspaceNode, error)

	UpdateNodeUrl() string

	UpdateNodeInput(int64, int64, string) (*WorkspaceNode, error)

	UpdateNodeInputUrl() string

	UploadDataSetFile(int64, string, string, string) (*DataSet, error)

	UploadDataSetFileUrl() string

	WithAccount(*AuthAccount) (Client, error)
}

type client struct {
	ApiPrefix  string
	ApiVersion string
	AuthToken  string
	Expiry     int
	HostAddr   string
	UserId     int

	requestBridge func() requestBridge
}

type clientPayload[P any] struct {
	Code   int
	Data   P
	Status string
}

type dataInstancesSlices struct {
}

func (dss dataInstancesSlices) graph(links []DataLink, instances []DataLinkInstance) []DataLinkInstance {
	var result []DataLinkInstance
	var idToLink = mapz.MappedInt64(links, func(link DataLink) int64 {
		if link.Id == nil {
			return -1
		}

		return *link.Id
	})

	for _, instance := range instances {
		if instance.DataLinkId != nil {
			if dl, ok := idToLink[*instance.DataLinkId]; ok {
				result = append(result, DataLinkInstance{
					Id:          instance.Id,
					Created:     instance.Created,
					Modified:    instance.Modified,
					Name:        instance.Name,
					Description: instance.Description,
					Visibility:  instance.Visibility,
					Flags:       instance.Flags,
					DataLinkId:  instance.DataLinkId,
					DataLink:    dl,
				})
			}
		}
	}

	return result
}

type dataSourceSlice struct {
	DataSource DataLinkInstance `json:"dataSource"`
	DataLink   DataLink         `json:"dataLink"`
}

type dataSourceSlices struct {
	dataInstancesSlices
	DataSources []DataLinkInstance `json:"dataSources"`
	DataLinks   []DataLink
}

func (dss dataSourceSlices) graph() []DataLinkInstance {
	return dss.dataInstancesSlices.graph(dss.DataLinks, dss.DataSources)
}

type dataStoreSlice struct {
	DataStore DataLinkInstance `json:"dataStore"`
	DataLink  DataLink         `json:"dataLink"`
}

type dataStoreSlices struct {
	dataInstancesSlices
	DataLinks  []DataLink
	DataStores []DataLinkInstance `json:"dataStores"`
}

func (dss dataStoreSlices) graph() []DataLinkInstance {
	return dss.dataInstancesSlices.graph(dss.DataLinks, dss.DataStores)
}

type oauthResponse struct {
	AccessToken      string `json:"access_token"`
	ExpiresIn        int    `json:"expires_in"`
	IdToken          string `json:"id_token"`
	NotBeforePolicy  int    `json:"not_before_policy"`
	RefreshExpiresIn int    `json:"refresh_expires_in"`
	RefreshToken     string `json:"refresh_token"`
	Scope            string `json:"scope"`
	SessionState     string `json:"session_state"`
	TokenType        string `json:"token_type"`
}

type solutionSlices struct {
	Solution       Solution       `json:"solution"`
	Workflows      []Workflow     `json:"workflows"`
	WorkflowLinks  []WorkflowLink `json:"workflowLinks"`
	WorkflowNodes  []WorkflowNode `json:"workflowNodes"`
	SmartFunctions []Function     `json:"smartFunctions"`
}

func (ss solutionSlices) graph() *Solution {
	var workflowsById = mapz.Mapped(ss.Workflows, func(workflow Workflow) string {
		return cast.ToString(workflow.Id)
	})
	var functionsById = mapz.Mapped(ss.SmartFunctions, func(function Function) string {
		return cast.ToString(function.Id)
	})
	var nodesByWorkflow = make(map[int64][]WorkflowNode)
	var nodesById = make(map[int64]WorkflowNode)
	var linksByWorkflow = make(map[int64][]WorkflowLink)
	var graphedWorkflows []Workflow

	for _, node := range ss.WorkflowNodes {
		nodesById[*node.Id] = node

		if node.WorkflowId != nil {
			var wf Workflow
			var ok bool

			if wf, ok = workflowsById[cast.ToString(*node.WorkflowId)]; ok {
				var nodeFunction *WorkflowNodeFunction

				if node.SmartFunctionId != nil {
					var function Function

					if function, ok = functionsById[cast.ToString(*node.SmartFunctionId)]; ok {
						nodeFunction = &WorkflowNodeFunction{
							Oem:     function.Oem,
							Handle:  function.Handle,
							Version: function.Version,
							Seq:     intz.IntToDefault(function.Seq, 0),
						}
					}
				}

				nodesByWorkflow[*wf.Id] = append(nodesByWorkflow[*wf.Id], WorkflowNode{
					Id:          node.Id,
					Handle:      node.Handle,
					Name:        node.Name,
					Description: node.Description,
					Props:       node.Props,
					Sf:          nodeFunction,
				})
			}
		}
	}

	for _, link := range ss.WorkflowLinks {
		if link.WorkflowId != nil {
			if wf, ok := workflowsById[cast.ToString(link.WorkflowId)]; ok {
				var leftNodeHandle, rightNodeHandle string

				if link.LhsNodeId != nil {
					var leftNode WorkflowNode

					if leftNode, ok = nodesById[*link.LhsNodeId]; ok {
						leftNodeHandle = leftNode.Handle
					}
				}

				if link.RhsNodeId != nil {
					var rightNode WorkflowNode

					if rightNode, ok = nodesById[*link.RhsNodeId]; ok {
						rightNodeHandle = rightNode.Handle
					}
				}

				if leftNodeHandle != "" && rightNodeHandle != "" {
					linksByWorkflow[*wf.Id] = append(linksByWorkflow[*wf.Id], WorkflowLink{
						LhsNodeId:   link.LhsNodeId,
						LhsNode:     leftNodeHandle,
						LhsNodePort: link.LhsNodePort,
						RhsNodeId:   link.RhsNodeId,
						RhsNode:     rightNodeHandle,
						RhsNodePort: link.RhsNodePort,
					})
				}
			}
		}
	}

	for _, wf := range slices.Collect(maps.Values(workflowsById)) {
		graphedWorkflows = append(graphedWorkflows, Workflow{
			Id:          wf.Id,
			Created:     wf.Created,
			Modified:    wf.Modified,
			Flags:       wf.Flags,
			Handle:      wf.Handle,
			Name:        wf.Name,
			Description: wf.Description,
			Links:       linksByWorkflow[*wf.Id],
			Nodes:       nodesByWorkflow[*wf.Id],
		})
	}

	return &Solution{
		Id:          ss.Solution.Id,
		Created:     ss.Solution.Created,
		Modified:    ss.Solution.Modified,
		Flags:       ss.Solution.Flags,
		Seq:         ss.Solution.Seq,
		Name:        ss.Solution.Name,
		Description: ss.Solution.Description,
		Oem:         ss.Solution.Oem,
		Handle:      ss.Solution.Handle,
		Version:     ss.Solution.Version,
		Digest:      ss.Solution.Digest,
		Workflows:   graphedWorkflows,
	}
}

type workspaceList struct {
	Workspaces []Workspace `json:"workspaces"`
}

type workspaceSlices struct {
	Workspace *Workspace `json:"workspace"`
}

type workspaceFlowSlices struct {
	WorkspaceFlow WorkspaceFlow `json:"workspaceFlow"`
	Solution      Solution      `json:"solution"`
	Workflow      Workflow      `json:"workflow"`
}

func (wfs workspaceFlowSlices) graph() *WorkspaceFlow {
	var solution = &Solution{
		Id:          wfs.Solution.Id,
		Created:     wfs.Solution.Created,
		Modified:    wfs.Solution.Modified,
		Flags:       wfs.Solution.Flags,
		Seq:         wfs.Solution.Seq,
		Name:        wfs.Solution.Name,
		Description: wfs.Solution.Description,
		Oem:         wfs.Solution.Oem,
		Handle:      wfs.Solution.Handle,
		Fqdn:        wfs.Solution.Fqdn,
		Version:     wfs.Solution.Version,
		Digest:      wfs.Solution.Digest,
		Workflows:   []Workflow{wfs.Workflow},
	}

	return &WorkspaceFlow{
		Id:          wfs.WorkspaceFlow.Id,
		Created:     wfs.WorkspaceFlow.Created,
		Modified:    wfs.WorkspaceFlow.Modified,
		WorkspaceId: wfs.WorkspaceFlow.WorkspaceId,
		SolutionId:  wfs.WorkspaceFlow.SolutionId,
		WorkflowId:  wfs.WorkspaceFlow.WorkflowId,
		Name:        wfs.WorkspaceFlow.Name,
		Description: wfs.WorkspaceFlow.Description,
		Flags:       wfs.WorkspaceFlow.Flags,
		Solution:    solution,
	}
}

type workspaceFlowsSlices struct {
	WorkspaceFlows []WorkspaceFlow `json:"workspaceFlows"`
	Solutions      []Solution      `json:"solutions"`
	Workflows      []Workflow      `json:"workflows"`
}

func (wfs workspaceFlowsSlices) graph() []WorkspaceFlow {
	var solutionMap = mapz.MappedInt64(wfs.Solutions, func(solution Solution) int64 {
		return intz.Int64ToDefault(solution.Id, -1)
	})
	var workflowMap = mapz.MappedInt64(wfs.Workflows, func(workflow Workflow) int64 {
		return intz.Int64ToDefault(workflow.Id, -1)
	})
	var result []WorkspaceFlow
	var ok bool

	if _, ok = solutionMap[-1]; ok {
		panic(errorWorkspaceFlowSlicesInvalid)
	}

	if _, ok = workflowMap[-1]; ok {
		panic(errorWorkspaceFlowSlicesInvalid)
	}

	for _, flow := range wfs.WorkspaceFlows {
		var flowCopy = flow
		var solCopy Solution
		var wfCopy Workflow

		if solCopy, ok = solutionMap[flow.SolutionId]; !ok {
			panic(errorWorkspaceFlowSlicesInvalid)
		}

		if wfCopy, ok = workflowMap[flow.WorkflowId]; !ok {
			panic(errorWorkspaceFlowSlicesInvalid)
		}

		flowCopy.Solution = &solCopy
		solCopy.Workflows = append(solCopy.Workflows, wfCopy)
		result = append(result, flowCopy)
	}

	return result
}

type workspaceNodeSlices struct {
	WorkspaceFlowNode WorkspaceNode `json:"workspaceFlowNode"`
	WorkflowNode      *WorkflowNode `json:"workflowNode"`
	SmartFunction     *Function     `json:"sf"`
	DataSets          []DataSet     `json:"dataSets"`
}

func (wns workspaceNodeSlices) graph() *WorkspaceNode {
	var dataSetById = mapz.MappedInt64(wns.DataSets, func(set DataSet) int64 {
		if set.Id != nil {
			return *set.Id
		}

		return -1
	})
	var dataPorts []WorkspaceNodePort

	for _, port := range wns.WorkspaceFlowNode.InputPorts {
		if port.DataSetId != nil {
			if ds, ok := dataSetById[*port.DataSetId]; ok {
				dataPorts = append(dataPorts, WorkspaceNodePort{
					DataSetId:     port.DataSetId,
					PortHandle:    port.PortHandle,
					DataSet:       &ds,
					SmartFunction: wns.SmartFunction,
				})
			}
		}
	}

	if wns.SmartFunction != nil {
		for _, port := range wns.SmartFunction.InputPorts {
			if !slices.ContainsFunc(dataPorts, func(p WorkspaceNodePort) bool {
				return p.PortHandle == port.Handle
			}) {
				dataPorts = append(dataPorts, WorkspaceNodePort{
					// make sure we have an entry for all InputPorts of the associated SF
					PortHandle:    port.Handle,
					SmartFunction: wns.SmartFunction,
				})
			}
		}
	}

	return &WorkspaceNode{
		Id:              wns.WorkspaceFlowNode.Id,
		WorkspaceId:     wns.WorkspaceFlowNode.WorkspaceId,
		WorkspaceFlowId: wns.WorkspaceFlowNode.WorkspaceFlowId,
		WorkflowNodeId:  wns.WorkspaceFlowNode.WorkflowNodeId,
		SmartFunctionId: wns.WorkspaceFlowNode.WorkflowNodeId,
		Flags:           wns.WorkspaceFlowNode.Flags,
		DataSourceIds:   wns.WorkspaceFlowNode.DataSourceIds,
		DataStoreIds:    wns.WorkspaceFlowNode.DataStoreIds,
		InputPorts:      dataPorts,
		SmartFunction:   wns.SmartFunction,
		WorkflowNode:    wns.WorkflowNode,
	}
}

type workspaceNodesSlices struct {
	WorkspaceFlow      *WorkspaceFlow  `json:"workspaceFlow"`
	WorkspaceFlowNodes []WorkspaceNode `json:"workspaceFlowNodes"`
	Solution           *Solution       `json:"solution"`
	SmartFunctions     []Function      `json:"smartFunctions"`
}

func (wns workspaceNodesSlices) nodes() []WorkspaceNode {
	var sfById = mapz.MappedInt64(wns.SmartFunctions, func(function Function) int64 {
		return function.Id
	})
	var result []WorkspaceNode

	for _, node := range wns.WorkspaceFlowNodes {
		if sf, ok := sfById[node.SmartFunctionId]; ok {
			result = append(result, node.withFunction(&sf))
		}
	}

	return result
}

type workspaceRunSlices struct {
	Run           WorkspaceRun  `json:"run"`
	WorkspaceFlow WorkspaceFlow `json:"workspaceFlow"`
	Solution      Solution      `json:"solution"`
	Workflow      Workflow      `json:"workflow"`
}

type workspaceRunsSlices struct {
	Runs      []WorkspaceRun `json:"runs"`
	Solutions []Solution     `json:"solutions"`
	Workflows []Workflow     `json:"workflows"`
}

func (wrs workspaceRunsSlices) graph() []WorkspaceRun {
	var solutionsById = mapz.MappedInt64(wrs.Solutions, func(solution Solution) int64 {
		return intz.Int64ToDefault(solution.Id, -1)
	})
	var workflowsById = mapz.MappedInt64(wrs.Workflows, func(workflow Workflow) int64 {
		return intz.Int64ToDefault(workflow.Id, -1)
	})
	var result []WorkspaceRun

	for _, r := range wrs.Runs {
		var solution *Solution
		var workflow *Workflow

		if r.SolutionId != nil {
			if sol, ok := solutionsById[*r.SolutionId]; ok {
				solution = &sol
			}
		}

		if r.WorkflowId != nil {
			if wf, ok := workflowsById[*r.WorkflowId]; ok {
				workflow = &wf
			}
		}

		result = append(result, r.withSolutionWorkflow(solution, workflow))
	}

	return result
}

func (c *client) CreateDataSet(dataSet *DataSet) (*DataSet, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathDataSet, "create"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[DataSet]{}).
				FormData(map[string]string{
					"workspaceId": cast.ToString(dataSet.WorkspaceId),
					"name":        dataSet.Name,
					"description": dataSet.Description,
					"handle":      dataSet.Handle,
				}).
				Post(url)

			if err == nil {
				return resultOrError(resp, func(body any) *DataSet {
					var payload = resp.Result().(*clientPayload[DataSet])

					return &payload.Data
				})
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) CreateDataSetUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathDataSet, "create")
}

func (c *client) CreateDataSource(instance *DataLinkInstance, props map[string]string) (*DataLinkInstance, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathDataSource, "create"); err == nil {
			var propString, _ = json.Marshal(props)
			var rb = c.requestBridge()
			var resp responseBridge

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[dataSourceSlice]{}).
				FormData(map[string]string{
					"name":        instance.Name,
					"description": instance.Description,
					"dataLinkId":  cast.ToString(instance.DataLinkId),
					"visibility":  strings.ToUpper(instance.Visibility),
					"active":      cast.ToString(true),
					"props":       string(propString),
				}).
				Post(url)

			if err == nil {
				return resultOrError(resp, func(body any) *DataLinkInstance {
					var payload = resp.Result().(*clientPayload[dataSourceSlice])

					// No need to graph(), here, but if ever needed see dataSourcesSlices
					return &payload.Data.DataSource
				})
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) CreateDataSourceUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathDataSource, "create")
}

func (c *client) CreateDataStore(instance *DataLinkInstance, props map[string]string) (*DataLinkInstance, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathDataStore, "create"); err == nil {
			var propString, _ = json.Marshal(props)
			var rb = c.requestBridge()
			var resp responseBridge

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[dataStoreSlice]{}).
				FormData(map[string]string{
					"name":        instance.Name,
					"description": instance.Description,
					"dataLinkId":  cast.ToString(instance.DataLinkId),
					"visibility":  strings.ToUpper(instance.Visibility),
					"active":      cast.ToString(true),
					"props":       string(propString),
				}).
				Post(url)

			if err == nil {
				return resultOrError(resp, func(body any) *DataLinkInstance {
					var payload = resp.Result().(*clientPayload[dataStoreSlice])

					// No need to graph(), here, but if ever needed see dataStoresSlices
					return &payload.Data.DataStore
				})
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) CreateDataStoreUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathDataStore, "create")
}

func (c *client) CreateWorkspace(workspace *Workspace) (*Workspace, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathWorkspace, "create"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[workspaceSlices]{}).
				FormData(map[string]string{
					"name":        workspace.Name,
					"description": workspace.Description,
					"visibility":  strings.ToUpper(workspace.Visibility),
					"rcEnabled":   cast.ToString(workspace.IsRcEnabled()),
				}).
				Post(url)

			if err == nil {
				return resultOrError(resp, func(body any) *Workspace {
					var payload = resp.Result().(*clientPayload[workspaceSlices])

					return payload.Data.Workspace
				})
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) CreateWorkspaceUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathWorkspace, "create")
}

func (c *client) CreateWorkspaceFlow(workspaceId int64, workflowId int64, name string, description string) (*WorkspaceFlow, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathWorkspace, "flow", "create"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *WorkspaceFlow

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[workspaceFlowSlices]{}).
				FormData(map[string]string{
					"workspaceId": cast.ToString(workspaceId),
					"workflowId":  cast.ToString(workflowId),
					"name":        name,
					"description": description,
				}).Post(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *WorkspaceFlow {
					var payload = resp.Result().(*clientPayload[workspaceFlowSlices])

					return &payload.Data.WorkspaceFlow
				}); err == nil {
					return result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) CreateWorkspaceFlowUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathWorkspace, "flow", "create")
}

func (c *client) CreateWorkspaceRun(flowId int64, name string, start bool) (*WorkspaceRun, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathRun, "create"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *WorkspaceRun

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[workspaceRunSlices]{}).
				FormData(map[string]string{
					"workspaceFlowId": cast.ToString(flowId),
					"start":           cast.ToString(start),
					"name":            name,
				}).Post(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *WorkspaceRun {
					var payload = resp.Result().(*clientPayload[workspaceRunSlices])

					return &payload.Data.Run
				}); err == nil {
					return result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) CreateWorkspaceRunUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathRun, "create")
}

func (c *client) ExportDataLink(oem, handle, version, sequence string) (*DataLink, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathDataLink, "exportByFqdn"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *DataLink

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[DataLink]{}).
				QueryParams(map[string]string{
					"oem":      oem,
					"handle":   handle,
					"version":  version,
					"sequence": sequence,
				}).Get(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *DataLink {
					var payload = resp.Result().(*clientPayload[DataLink])

					return &payload.Data
				}); err == nil {
					// broker chose to answer with successful empty definition, which is an error
					if result.Handle == "" {
						return nil, errorDatalinkUnknown
					}

					return result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) FindDataLink(oem, handle, version string) (*DataLink, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathDataLink, "getByFqdn"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *DataLink

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[DataLink]{}).
				QueryParams(map[string]string{
					"oem":     oem,
					"handle":  handle,
					"version": version,
				}).Get(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *DataLink {
					var payload = resp.Result().(*clientPayload[DataLink])

					return &payload.Data
				}); err == nil {
					return result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) FindSolution(oem, handle, version string) (*Solution, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathSolution, "readByFqdn"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *Solution

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[solutionSlices]{}).
				QueryParams(map[string]string{
					"oem":     oem,
					"handle":  handle,
					"version": version,
				}).Get(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *Solution {
					var payload = resp.Result().(*clientPayload[solutionSlices])

					return payload.Data.graph()
				}); err == nil {
					return result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) FindSolutionUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathSolution, "readByFqdn")
}

func (c *client) GetAuthToken() string {
	return c.AuthToken
}

func (c *client) GetExpiry() int {
	return c.Expiry
}

func (c *client) GetFunction(id int64) (*Function, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathFunction, "get"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *Function

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[Function]{}).
				QueryParams(map[string]string{
					"id": cast.ToString(id),
				}).
				Get(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *Function {
					var payload = resp.Result().(*clientPayload[Function])

					return &payload.Data
				}); err == nil {
					return result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) GetFunctionUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathFunction, "get")
}

func (c *client) GetHostAddr() string {
	return c.HostAddr
}

func (c *client) GetNode(id int64) (*WorkspaceNode, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathWorkspaceNode, "get"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *WorkspaceNode

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[WorkspaceNode]{}).
				QueryParams(map[string]string{
					"id": cast.ToString(id),
				}).
				Get(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *WorkspaceNode {
					var payload = resp.Result().(*clientPayload[WorkspaceNode])

					return &payload.Data
				}); err == nil {
					return result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) GetNodeUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathWorkspaceNode, "get")
}

func (c *client) GetSolution(id int64) (*Solution, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathSolution, "get"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *Solution

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[Solution]{}).
				QueryParams(map[string]string{
					"id": cast.ToString(id),
				}).
				Get(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *Solution {
					var payload = resp.Result().(*clientPayload[Solution])

					return &payload.Data
				}); err == nil {
					return result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) GetSolutionUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathSolution, "get")
}

func (c *client) GetTimeout() int {
	var bridge = c.requestBridge()

	return int(bridge.Timeout() / time.Second)
}

func (c *client) GetUserId() int {
	return c.UserId
}

func (c *client) InspectNode(id int64) (*WorkspaceNode, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathWorkspaceNode, "read"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *WorkspaceNode

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[workspaceNodeSlices]{}).
				QueryParams(map[string]string{
					"id": cast.ToString(id),
				}).
				Get(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *WorkspaceNode {
					var payload = resp.Result().(*clientPayload[workspaceNodeSlices])

					return payload.Data.graph()
				}); err == nil {
					return result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) InspectNodeUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathWorkspaceNode, "read")
}

func (c *client) ListDataLinks(oem, handle string, flags int) ([]DataLink, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathDataLink, "list"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *[]DataLink

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[[]DataLink]{}).
				QueryParams(map[string]string{
					"oem":    oem,
					"handle": handle,
					"flags":  cast.ToString(flags),
				}).
				Get(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *[]DataLink {
					var payload = resp.Result().(*clientPayload[[]DataLink])

					return &payload.Data
				}); err == nil {
					return *result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) ListDataLinksUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathDataLink, "list")
}

func (c *client) ListDataSetFiles(id int64, path string) ([]DataSetFile, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathDataSetFile, "list"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *[]DataSetFile

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[[]DataSetFile]{}).
				QueryParams(map[string]string{
					"id":   cast.ToString(id),
					"path": stringz.FirstNonEmpty(path, "/"),
				}).
				Get(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *[]DataSetFile {
					var payload = resp.Result().(*clientPayload[[]DataSetFile])

					return &payload.Data
				}); err == nil {
					return *result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) ListDataSetFilesUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathDataSetFile, "list")
}

func (c *client) ListDataSources() ([]DataLinkInstance, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathDataSource, "list"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *[]DataLinkInstance

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[*dataSourceSlices]{}).
				Get(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *[]DataLinkInstance {
					var payload = resp.Result().(*clientPayload[*dataSourceSlices])
					var sources = payload.Data.graph()

					return &sources
				}); err == nil {
					return *result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) ListDataSourcesUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathDataSource, "list")
}

func (c *client) ListDataStores() ([]DataLinkInstance, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathDataStore, "list"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *[]DataLinkInstance

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[*dataStoreSlices]{}).
				Get(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *[]DataLinkInstance {
					var payload = resp.Result().(*clientPayload[*dataStoreSlices])
					var stores = payload.Data.graph()

					return &stores
				}); err == nil {
					return *result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) ListDataStoresUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathDataStore, "list")
}

func (c *client) ListSolutions(oem string) ([]Solution, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathSolution, "list"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *[]Solution

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[[]Solution]{}).
				QueryParams(map[string]string{
					"oem":   oem,
					"mask":  cast.ToString(SolutionFlags.Released | SolutionFlags.Active),
					"flags": cast.ToString(SolutionFlags.Active),
				}).
				Get(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *[]Solution {
					var payload = resp.Result().(*clientPayload[[]Solution])

					return &payload.Data
				}); err == nil {
					return *result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) ListSolutionsUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathSolution, "list")
}

func (c *client) ListWorkspaceFlows(workspaceId int64, mask, flags int) ([]WorkspaceFlow, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathWorkspaceFlow, "listByWorkspace"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *[]WorkspaceFlow

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[*workspaceFlowsSlices]{}).
				QueryParams(map[string]string{
					"workspaceId": cast.ToString(workspaceId),
					"mask":        cast.ToString(mask),
					"flags":       cast.ToString(flags),
				}).
				Get(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *[]WorkspaceFlow {
					var payload = resp.Result().(*clientPayload[*workspaceFlowsSlices])
					var flows = payload.Data.graph()

					return &flows
				}); err == nil {
					return *result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) ListWorkspaceFlowsUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathWorkspaceFlow, "listByWorkspace")
}

func (c *client) ListWorkspaceNodes(flowId int64) ([]WorkspaceNode, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathWorkspaceFlow, "read"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *[]WorkspaceNode

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[*workspaceNodesSlices]{}).
				QueryParams(map[string]string{
					"id": cast.ToString(flowId),
				}).
				Get(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *[]WorkspaceNode {
					var payload = resp.Result().(*clientPayload[*workspaceNodesSlices])
					var flows = payload.Data.nodes()

					return &flows
				}); err == nil {
					return *result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) ListWorkspaceNodesUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathWorkspaceFlow, "read")
}

func (c *client) ListWorkspaceRuns(workspaceId int64, mask, flags int) ([]WorkspaceRun, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathRun, "listByWorkspace"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *[]WorkspaceRun

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[*workspaceRunsSlices]{}).
				QueryParams(map[string]string{
					"workspaceId": cast.ToString(workspaceId),
					"mask":        cast.ToString(mask),
					"flags":       cast.ToString(flags),
				}).
				Get(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *[]WorkspaceRun {
					var payload = resp.Result().(*clientPayload[*workspaceRunsSlices])
					var flows = payload.Data.graph()

					return &flows
				}); err == nil {
					return *result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) ListWorkspaceRunsUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathRun, "listByWorkspace")
}

func (c *client) ListWorkspaces(mask, flags int) ([]Workspace, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathWorkspace, "list"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *[]Workspace

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[*workspaceList]{}).
				QueryParams(map[string]string{
					"mask":  cast.ToString(mask),
					"flags": cast.ToString(flags),
				}).
				Get(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *[]Workspace {
					var payload = resp.Result().(*clientPayload[*workspaceList])

					return &payload.Data.Workspaces
				}); err == nil {
					return *result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) ListWorkspacesUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathWorkspace, "list")
}

func (c *client) Login(username string, enclave *memguard.Enclave) (*AuthSession, error) {
	var err error
	var url string

	if url, err = c.makeUrl(pathSession, "create"); err == nil {
		var rb = c.requestBridge()
		var locked = secretz.FromEnclave(enclave)
		var resp responseBridge

		defer c.closeSilently(rb)
		defer locked.Destroy()
		resp, err = rb.Json().
			Resulting(&clientPayload[Session]{}).
			FormData(map[string]string{
				"email":    username,
				"password": locked.String(),
				"expiry":   strconv.FormatInt(int64(c.Expiry*60), 10),
			}).
			Post(url)

		if err == nil {
			return c.sessionOrError(resp, username)
		}
	}

	return nil, err
}

func (c *client) LoginUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathSession, "create")
}

func (c *client) Logout(sessionId string) error {
	var url string
	var err error

	if url, err = c.makeUrl(pathSession, "delete"); err == nil {
		var rb = c.requestBridge()
		var resp responseBridge

		defer c.closeSilently(rb)
		resp, err = rb.Json().
			Cookie(c.makeCookie()).
			Resulting(&clientPayload[Session]{}).
			FormData(map[string]string{
				"id": sessionId,
			}).
			Post(url)

		if resp != nil && !resp.IsStatusSuccess() {
			if resp.Status() != "" {
				err = errors.New(resp.Status())
			} else {
				err = fmt.Errorf("could not reach %s", c.HostAddr)
			}
		}

		return err
	}

	return nil
}

func (c *client) LogoutUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathSession, "delete")
}

func (c *client) OidcDeviceCode(deviceUrl string, deviceClient *DeviceClient) (*DeviceAuth, error) {
	if deviceUrl != "" {
		var rb = c.requestBridge()
		var resp responseBridge
		var err error

		defer c.closeSilently(rb)
		resp, err = rb.Form().
			Resulting(&DeviceAuth{}).
			FormData(map[string]string{
				"client_id": deviceClient.ClientId,
				"scope":     deviceClient.ClientScope,
			}).
			Post(deviceUrl)

		if err != nil {
			return nil, err
		}

		return resultOrError(resp, func(body any) *DeviceAuth {
			return resp.Result().(*DeviceAuth)
		})
	}

	return nil, errors.New("missing device url")
}

func (c *client) OidcDeviceUrl() (string, error) {
	var url string
	var err error

	if url, err = c.makeUrl(pathOidcDevice); err == nil {
		var rb = c.requestBridge()
		var resp responseBridge
		var result *string

		defer c.closeSilently(rb)
		resp, err = rb.Json().
			Cookie(c.makeCookie()).
			Resulting(&clientPayload[string]{}).
			Get(url)

		if err == nil {
			if result, err = resultOrError(resp, func(body any) *string {
				var payload = resp.Result().(*clientPayload[string])

				return &payload.Data
			}); err == nil && *result != "" {
				return *result, nil
			}

			if err == nil {
				err = errorNotFound
			}
		}
	}

	return "", err
}

func (c *client) OidcTokenCreate(tokenUrl string, deviceCode string, deviceClient *DeviceClient) (string, error) {
	if tokenUrl != "" {
		var rb = c.requestBridge()
		var resp responseBridge
		var result *oauthResponse
		var err error

		defer c.closeSilently(rb)
		resp, err = rb.Form().
			Resulting(&oauthResponse{}).
			FormData(map[string]string{
				"client_id":   deviceClient.ClientId,
				"device_code": deviceCode,
				"grant_type":  deviceClient.GrantType,
			}).
			Post(tokenUrl)

		if err == nil {
			if result, err = resultOrError(resp, func(body any) *oauthResponse {
				return resp.Result().(*oauthResponse)
			}); err == nil {
				return result.AccessToken, nil
			}
		}

		return "", err
	}

	return "", errors.New("missing token url")
}

func (c *client) OidcTokenSession(tokenUrl, token string) (*AuthSession, error) {
	var url string
	var err error

	if url, err = c.makeUrl(pathSession, "oidc"); err == nil {
		var rb = c.requestBridge()
		var resp responseBridge

		defer c.closeSilently(rb)
		resp, _ = rb.Json().
			Cookie(c.makeCookie()).
			Resulting(&clientPayload[Session]{}).
			FormData(map[string]string{
				"accessToken": token,
			}).
			Post(url)

		return c.sessionOrError(resp, filepath.Base(tokenUrl))
	}

	return nil, err
}

func (c *client) OidcTokenUrl() (string, error) {
	var url string
	var err error

	if url, err = c.makeUrl(pathOidcToken); err == nil {
		var rb = c.requestBridge()
		var resp responseBridge
		var result *string

		defer c.closeSilently(rb)
		resp, err = rb.Json().
			Cookie(c.makeCookie()).
			Resulting(&clientPayload[string]{}).
			Get(url)

		if err == nil {
			if result, err = resultOrError(resp, func(body any) *string {
				var payload = resp.Result().(*clientPayload[string])

				return &payload.Data
			}); err == nil {
				return *result, nil
			}
		}
	}

	return "", err
}

func (c *client) ProvisionFunction(function *Function, extras map[string]any) (*shared.Identity, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathFunction, "provision"); err == nil {
			var functionBytes, _ = json.Marshal(function.toModel())
			var expandedMap map[string]any

			if expandedMap, err = jsonExpand(functionBytes, extras); err == nil {
				var modelBytes, _ = json.Marshal(expandedMap)
				var rb = c.requestBridge()
				var resp responseBridge

				defer c.closeSilently(rb)
				resp, err = rb.Json().
					Cookie(c.makeCookie()).
					Resulting(&clientPayload[provisionData]{}).
					FormData(map[string]string{
						"model": string(modelBytes),
					}).
					Post(url)

				if err == nil {
					return resultOrError(resp, func(body any) *shared.Identity {
						var payload = resp.Result().(*clientPayload[provisionData])
						var result = payload.Data.Sf.asIdentity()

						result.Auth = payload.Data.Auth
						return result
					})
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) ProvisionFunctionUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathFunction, "provision")
}

func (c *client) PublishDataLink(link *DataLink) (*DataLink, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathDataLink, "publish"); err == nil {
			var modelBytes, _ = json.Marshal(link)
			var rb = c.requestBridge()
			var resp responseBridge

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[DataLink]{}).
				FormData(map[string]string{
					"model": string(modelBytes),
				}).
				Post(url)

			if err == nil {
				return resultOrError(resp, func(body any) *DataLink {
					var payload = resp.Result().(*clientPayload[DataLink])

					return &payload.Data
				})
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) PublishDataLinkUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathDataLink, "publish")
}

func (c *client) PublishFunction(identity *shared.Identity) (*Function, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathFunction, "publish"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[publishingData]{}).
				FormData(map[string]string{
					"id":     identity.Id,
					"digest": identity.Hash,
				}).
				Post(url)

			if err == nil {
				return resultOrError(resp, func(body any) *Function {
					var payload = resp.Result().(*clientPayload[publishingData])

					return &payload.Data.Sf
				})
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) PublishFunctionUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathFunction, "publish")
}

func (c *client) PublishSolution(solution *Solution) (*Solution, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathOemSolution, "publish"); err == nil {
			var solutionBytes, _ = json.Marshal(solution)
			var rb = c.requestBridge()
			var resp responseBridge

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[solutionSlices]{}).
				FormData(map[string]string{
					"solution": string(solutionBytes),
				}).
				Post(url)

			if err == nil {
				return resultOrError(resp, func(body any) *Solution {
					var payload = resp.Result().(*clientPayload[solutionSlices])
					var graph = &payload.Data

					return &graph.Solution
				})
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) PublishSolutionUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathOemSolution, "publish")
}

func (c *client) ReadWorkspaceFlow(flowId int64) (*WorkspaceFlow, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathWorkspaceFlow, "read"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *WorkspaceFlow

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[workspaceFlowSlices]{}).
				QueryParams(map[string]string{
					"id": cast.ToString(flowId),
				}).
				Get(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *WorkspaceFlow {
					var payload = resp.Result().(*clientPayload[workspaceFlowSlices])

					return payload.Data.graph()
				}); err == nil {
					return result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) ReadWorkspaceFlowUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathWorkspaceFlow, "read")
}

func (c *client) Session() (*Session, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathSession, "get"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[Session]{}).
				Get(url)

			if err == nil {
				return resultOrError(resp, func(body any) *Session {
					var payload = resp.Result().(*clientPayload[Session])

					return &payload.Data
				})
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) SessionUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathSession, "get")
}

func (c *client) SessionValid(session *Session) bool {
	return session.Id > 0 && session.UserId == c.UserId
}

func (c *client) StartWorkspaceRun(runId int64) (*WorkspaceRun, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathRun, "start"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge
			var result *WorkspaceRun

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[WorkspaceRun]{}).
				FormData(map[string]string{
					"id": cast.ToString(runId),
				}).Post(url)

			if err == nil {
				if result, err = resultOrError(resp, func(body any) *WorkspaceRun {
					var payload = resp.Result().(*clientPayload[WorkspaceRun])

					return &payload.Data
				}); err == nil {
					return result, nil
				}
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) StartWorkspaceRunUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathRun, "start")
}

func (c *client) UpdateDataSource(instance *DataLinkInstance, props map[string]string) (*DataLinkInstance, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathDataSource, "update"); err == nil {
			var propString, _ = json.Marshal(props)
			var rb = c.requestBridge()
			var resp responseBridge

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[DataLinkInstance]{}).
				FormData(map[string]string{
					"id":          cast.ToString(instance.Id),
					"name":        instance.Name,
					"description": instance.Description,
					"dataLinkId":  cast.ToString(instance.DataLinkId),
					"visibility":  strings.ToUpper(instance.Visibility),
					"active":      cast.ToString(true),
					"props":       string(propString),
				}).
				Post(url)

			if err == nil {
				return resultOrError(resp, func(body any) *DataLinkInstance {
					var payload = resp.Result().(*clientPayload[DataLinkInstance])

					return &payload.Data
				})
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) UpdateDataSourceUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathDataSource, "update")
}

func (c *client) UpdateDataStore(instance *DataLinkInstance, props map[string]string) (*DataLinkInstance, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathDataStore, "update"); err == nil {
			var propString, _ = json.Marshal(props)
			var rb = c.requestBridge()
			var resp responseBridge

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[DataLinkInstance]{}).
				FormData(map[string]string{
					"id":          cast.ToString(instance.Id),
					"name":        instance.Name,
					"description": instance.Description,
					"dataLinkId":  cast.ToString(instance.DataLinkId),
					"visibility":  strings.ToUpper(instance.Visibility),
					"active":      cast.ToString(true),
					"props":       string(propString),
				}).
				Post(url)

			if err == nil {
				return resultOrError(resp, func(body any) *DataLinkInstance {
					var payload = resp.Result().(*clientPayload[DataLinkInstance])

					return &payload.Data
				})
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) UpdateDataStoreUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathDataStore, "update")
}

func (c *client) UpdateFlowStatus(flowId int64) (*WorkspaceFlow, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathWorkspaceFlow, "updateStatus"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[WorkspaceFlow]{}).
				FormData(map[string]string{
					"id": cast.ToString(flowId),
				}).
				Post(url)

			if err == nil {
				return resultOrError(resp, func(body any) *WorkspaceFlow {
					var payload = resp.Result().(*clientPayload[WorkspaceFlow])

					return &payload.Data
				})
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) UpdateFlowStatusUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathWorkspaceFlow, "updateStatus")
}

func (c *client) UpdateNode(node *WorkspaceNode) (*WorkspaceNode, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathWorkspaceNode, "update"); err == nil {
			var dataSourceIds = slicez.Transform(node.DataSourceIds, intz.Int64ToString)
			var dataStoreIds = slicez.Transform(node.DataStoreIds, intz.Int64ToString)
			var rb = c.requestBridge()
			var resp responseBridge

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[WorkspaceNode]{}).
				FormData(map[string]string{
					"id":              cast.ToString(node.Id),
					"dataSourceIds":   strings.Join(dataSourceIds, ","),
					"dataStoreIds":    strings.Join(dataStoreIds, ","),
					"smartFunctionId": cast.ToString(node.SmartFunctionId),
				}).
				Post(url)

			if err == nil {
				return resultOrError(resp, func(body any) *WorkspaceNode {
					var payload = resp.Result().(*clientPayload[WorkspaceNode])

					return &payload.Data
				})
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) UpdateNodeUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathWorkspaceNode, "update")
}

func (c *client) UpdateNodeInput(nodeId, dataSetId int64, portHandle string) (*WorkspaceNode, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathWorkspaceNode, "updateInputPort"); err == nil {
			var rb = c.requestBridge()
			var resp responseBridge

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[WorkspaceNode]{}).
				FormData(map[string]string{
					"id":        cast.ToString(nodeId),
					"handle":    portHandle,
					"dataSetId": cast.ToString(dataSetId),
				}).
				Post(url)

			if err == nil {
				return resultOrError(resp, func(body any) *WorkspaceNode {
					var payload = resp.Result().(*clientPayload[WorkspaceNode])

					return &payload.Data
				})
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) UpdateNodeInputUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathWorkspaceNode, "updateInputPort")
}

func (c *client) UploadDataSetFile(dataSetId int64, localPath string, renamed string, path string) (*DataSet, error) {
	if c.AuthToken != "" {
		var url string
		var err error

		if url, err = c.makeUrl(pathDataSetFile, "upload"); err == nil {
			var rb = c.requestBridge()
			var formData = map[string]string{
				"id": cast.ToString(dataSetId),
			}
			var resp responseBridge

			if renamed != "" {
				formData["name"] = renamed
			}

			if path != "" {
				formData["path"] = path
			}

			defer c.closeSilently(rb)
			resp, err = rb.Json().
				Cookie(c.makeCookie()).
				Resulting(&clientPayload[DataSet]{}).
				SetFile("file", localPath).
				SetMultipartFormData(formData).
				Post(url)

			if err == nil {
				return resultOrError(resp, func(body any) *DataSet {
					var payload = resp.Result().(*clientPayload[DataSet])

					return &payload.Data
				})
			}
		}

		return nil, err
	}

	return nil, errorNoAuth
}

func (c *client) UploadDataSetFileUrl() string {
	return c.makeHostUrl(c.HostAddr, c.ApiVersion, pathDataSetFile, "upload")
}

func (c *client) WithAccount(account *AuthAccount) (Client, error) {
	panicz.RequiresNotNil("account", account)

	if !account.IsExpired() {
		c.ApiPrefix = account.ApiPrefix
		c.ApiVersion = account.ApiVersion
		c.AuthToken = account.Token
		c.UserId = account.UserId
		return c, nil
	}

	return nil, errorSessionExpired
}

func (c *client) authFromCookie(name string, cookies []*http.Cookie) string {
	for _, cookie := range cookies {
		if cookie.Name == name {
			return cookie.Value
		}
	}

	return ""
}

func (c *client) closeSilently(client io.Closer) {
	_ = client.Close()
}

func (c *client) makeHostUrl(host, apiVersion string, path path, rpc ...string) string {
	var result []string
	var apiPrefix string

	if !strings.HasPrefix(host, "http") {
		result = append(result, env.DefaultProtocolPrefix(host))
	}

	if c.ApiPrefix == "" {
		apiPrefix = apiVersion
	} else {
		apiPrefix = fmt.Sprintf("%s/%s", c.ApiPrefix, apiVersion)
	}

	result = append(result, sanitizeHostUrl(host), apiPrefix, string(path))

	if len(rpc) > 0 {
		result = append(result, rpc...)
	}

	return strings.Join(result, "/")
}

func (c *client) makeCookie() *http.Cookie {
	return &http.Cookie{Name: defaultCookieName, Value: c.AuthToken}
}

func (c *client) makeUrl(path path, rpc ...string) (string, error) {
	if c.HostAddr == "" {
		return "", errorInvalidHost
	}

	return c.makeHostUrl(c.HostAddr, c.ApiVersion, path, rpc...), nil
}

func (c *client) sessionOrError(resp responseBridge, username string) (*AuthSession, error) {
	var result *AuthSession
	var err error

	if resp.IsStatusSuccess() {
		var cookieValue = c.authFromCookie(defaultCookieName, resp.Cookies())

		if cookieValue == "" {
			err = errorNoToken
		} else {
			var payload = resp.Result().(*clientPayload[Session])

			c.AuthToken = cookieValue
			c.UserId = payload.Data.UserId
			result = NewAuthSession(&payload.Data, c.ApiPrefix, c.ApiVersion, username, cookieValue)
		}
	} else if resp.Status() != "" {
		err = errors.New(resp.Status())
	} else {
		err = fmt.Errorf("could not reach %s", c.HostAddr)
	}

	return result, err
}

type ClientFactory struct {
	Active func(string) (Client, error)
	Get    func(string, string) (Client, error)
	Legacy func(string, string, string) Client
	New    func(string, path, version) Client
	Seed   func(string, string) (Client, error)
}

func ActiveClient(authFile string) (Client, error) {
	var auth = NewAuthData(authFile)

	if auth.Active >= 0 && len(auth.Accounts) > 0 {
		var account = auth.Accounts[auth.Active]
		var result Client

		if result = clientByHost[account.HostAddr]; result == nil {
			var err error

			if result, err = BaseClient(account.HostAddr, account.ApiPrefix, account.ApiVersion).
				WithAccount(account); err == nil {
				clientByHost[account.HostAddr] = result
				return result, nil
			}

			return nil, err
		}

		return result, nil
	}

	return nil, ErrorNoLogin
}

func GetClient(authFile string, addr string) (Client, error) {
	var key = sanitizeHostUrl(addr)
	var result Client

	if result = clientByHost[key]; result == nil {
		var auth = NewAuthData(authFile)
		var account *AuthAccount
		var err error

		if account, err = auth.Find(key); err == nil {
			if result, err = BaseClient(key, account.ApiPrefix, account.ApiVersion).
				WithAccount(account); err == nil {
				clientByHost[key] = result
				return result, nil
			}
		}

		return nil, err
	}

	return result, nil
}

func BaseClient(addr, prefix, version string) Client {
	return newClientWithBridge(addr, prefix, version, defaultExpiryMinutes, func() requestBridge {
		var cl = resty.New().
			AddRequestMiddleware(protocolGateChecker).
			SetTimeout(defaultTimeoutSeconds * time.Second)

		return &restyBridge{
			client:  cl,
			request: cl.R(),
		}
	})
}

func NewClient(addr string, prefix path, version version) Client {
	return BaseClient(addr, string(prefix), string(version))
}

func SeedClient(addr string, authToken string) (Client, error) {
	var key = sanitizeHostUrl(addr)
	var account = &AuthAccount{
		HostAddr: addr,
		AuthSession: &AuthSession{
			Created:   -1,
			Expiry:    -1,
			SessionId: -1,
			Token:     authToken,
			UserId:    -1,
			Username:  "token",
		},
	}

	clientByHost[key], _ = NewClient(key, apiPrefix1, apiVersion1).WithAccount(account)
	return clientByHost[key], nil
}

func NewClientFactory() *ClientFactory {
	return &ClientFactory{
		Active: ActiveClient,
		Get:    GetClient,
		Legacy: BaseClient,
		New:    NewClient,
		Seed:   SeedClient,
	}
}

func jsonExpand(bytes []byte, extras map[string]any) (map[string]any, error) {
	var expandedMap = map[string]any{}
	var err error

	if err = json.Unmarshal(bytes, &expandedMap); err == nil {
		var keys = slices.Collect(maps.Keys(expandedMap))

		for k, v := range extras {
			if !slices.ContainsFunc(keys, func(s string) bool {
				return strings.EqualFold(s, k)
			}) {
				expandedMap[k] = v
			}
		}

		return expandedMap, err
	}

	return nil, err
}

func newClientWithBridge(addr, apiPrefix, apiVersion string, expiry int, bridge func() requestBridge) Client {
	return &client{
		ApiPrefix:     apiPrefix,
		ApiVersion:    apiVersion,
		Expiry:        expiry,
		HostAddr:      addr,
		requestBridge: bridge,
	}
}

func resultOrError[T any](response responseBridge, transformer func(body any) *T) (*T, error) {
	if response != nil {
		if response.IsStatusSuccess() {
			return transformer(response.Result()), nil
		} else if response.StatusCode() == 400 {
			var bytes = response.Bytes()

			if bytes != nil {
				var respError Error

				if err := json.Unmarshal(bytes, &respError); err == nil {
					return nil, task.NewRequestError(respError.Message, respError.Code)
				}

				return nil, task.NewRequestError(string(bytes), response.StatusCode())
			}

			return nil, clientErrors[400]
		}

		return nil, mapz.GetOrDefault(clientErrors, response.StatusCode(), func() error {
			var message = fmt.Sprintf("%d %s", response.StatusCode(), response.Status())

			return task.NewRequestError(message, response.StatusCode())
		})
	}

	return nil, errorNoResponse
}

func sanitizeHostUrl(hostUrl string) string {
	if strings.HasSuffix(hostUrl, "/") {
		return hostUrl[:len(hostUrl)-1]
	}

	return hostUrl
}
