package api

import (
	"context"
	"fmt"

	"github.com/sokolanvv/backend/db"
)

type Server struct {
	DB *db.Store
}

func NewServer(store *db.Store) *Server {
	return &Server{
		DB: store,
	}
}

func (s Server) ListAlarms(ctx context.Context, request ListAlarmsRequestObject) (ListAlarmsResponseObject, error) {
	fmt.Println(ctx)

	if request.Params.State != nil {
		fmt.Println(*request.Params.State)
	} else {
		fmt.Println("No State")
	}

	if request.Params.Limit != nil {
		fmt.Println(*request.Params.Limit)
	} else {
		fmt.Println("No Limit")
	}

	if request.Params.SiteId != nil {
		fmt.Println(*request.Params.SiteId)
	} else {
		fmt.Println("No SiteId")
	}

	if request.Params.Cursor != nil {
		fmt.Println(*request.Params.Cursor)
	} else {
		fmt.Println("No Cursor")
	}

	cur := "lox"
	p := &cur

	return ListAlarms200JSONResponse{
		Items:      make([]Alarm, 10),
		NextCursor: p,
	}, nil
}

func (s Server) AcknowledgeAlarm(ctx context.Context, request AcknowledgeAlarmRequestObject) (AcknowledgeAlarmResponseObject, error) {
	fmt.Println("<AcknowledgeAlarm>\n")

	fmt.Println(request.AlarmId)

	if request.Body != nil {
		fmt.Println(*request.Body)
	} else {
		fmt.Println("No Body")
	}

	fmt.Println("\n</AcknowledgeAlarm>")

	return AcknowledgeAlarm200JSONResponse{}, nil
}

func (s Server) Login(ctx context.Context, request LoginRequestObject) (LoginResponseObject, error) {
	fmt.Println("Login\n")

	fmt.Println(request.Body.Login)
	fmt.Println(request.Body.Password)

	fmt.Println("\nLogin")

	cookie := "cock"
	p := &cookie

	phone := "898726038"
	p_phone := &phone

	smt := struct {
		Id   string           `json:"id"`
		Name string           `json:"name"`
		Type OrganizationType `json:"type"`
	}{
		Id:   "das",
		Name: "dfgrfdv",
		Type: OrganizationTypeOwner,
	}

	return Login200JSONResponse{
		Body: Me{
			FullName:     "Dog Jonson",
			Id:           "balls",
			Login:        request.Body.Login,
			Organization: smt,
			Phone:        p_phone,
			Role:         RoleAdmin,
		},
		Headers: Login200ResponseHeaders{
			SetCookie: p,
		},
	}, nil
}

func (s Server) Logout(ctx context.Context, request LogoutRequestObject) (LogoutResponseObject, error) {
	fmt.Println("Logout\n")

	fmt.Println("\nLogout")

	return Logout204Response{}, nil
}

func (s Server) GetMe(ctx context.Context, request GetMeRequestObject) (GetMeResponseObject, error) {
	fmt.Println("GetMe\n")

	fmt.Println(request.Params.SessionId)

	fmt.Println("\nGetMe")

	return GetMe200JSONResponse{}, nil
}

func (s Server) GetCounters(ctx context.Context, request GetCountersRequestObject) (GetCountersResponseObject, error) {
	return GetCounters200JSONResponse{}, nil
}

func (s Server) ListNotifications(ctx context.Context, request ListNotificationsRequestObject) (ListNotificationsResponseObject, error) {
	return ListNotifications200JSONResponse{}, nil
}

func (s Server) MarkNotificationRead(ctx context.Context, request MarkNotificationReadRequestObject) (MarkNotificationReadResponseObject, error) {
	return MarkNotificationRead204Response{}, nil
}

func (s Server) ListOrganizations(ctx context.Context, request ListOrganizationsRequestObject) (ListOrganizationsResponseObject, error) {
	return ListOrganizations200JSONResponse{}, nil
}

func (s Server) CreateOrganization(ctx context.Context, request CreateOrganizationRequestObject) (CreateOrganizationResponseObject, error) {
	return CreateOrganization201JSONResponse{}, nil
}

func (s Server) DeleteOrganization(ctx context.Context, request DeleteOrganizationRequestObject) (DeleteOrganizationResponseObject, error) {
	return DeleteOrganization204Response{}, nil
}

func (s Server) UpdateOrganization(ctx context.Context, request UpdateOrganizationRequestObject) (UpdateOrganizationResponseObject, error) {
	return UpdateOrganization200JSONResponse{}, nil
}

func (s Server) ListRefillRequests(ctx context.Context, request ListRefillRequestsRequestObject) (ListRefillRequestsResponseObject, error) {
	return ListRefillRequests200JSONResponse{}, nil
}

func (s Server) CreateRefillRequest(ctx context.Context, request CreateRefillRequestRequestObject) (CreateRefillRequestResponseObject, error) {
	return CreateRefillRequest201JSONResponse{}, nil
}

func (s Server) AcceptRefillRequest(ctx context.Context, request AcceptRefillRequestRequestObject) (AcceptRefillRequestResponseObject, error) {
	return AcceptRefillRequest200JSONResponse{}, nil
}

func (s Server) CancelRefillRequest(ctx context.Context, request CancelRefillRequestRequestObject) (CancelRefillRequestResponseObject, error) {
	return CancelRefillRequest200JSONResponse{}, nil
}

func (s Server) GetConsumptionReport(ctx context.Context, request GetConsumptionReportRequestObject) (GetConsumptionReportResponseObject, error) {
	return GetConsumptionReport200JSONResponse{}, nil
}

func (s Server) GetRefillReport(ctx context.Context, request GetRefillReportRequestObject) (GetRefillReportResponseObject, error) {
	return GetRefillReport200JSONResponse{}, nil
}

func (s Server) ListSites(ctx context.Context, request ListSitesRequestObject) (ListSitesResponseObject, error) {
	return ListSites200JSONResponse{}, nil
}

func (s Server) CreateSite(ctx context.Context, request CreateSiteRequestObject) (CreateSiteResponseObject, error) {
	return CreateSite201JSONResponse{}, nil
}

func (s Server) DeleteSite(ctx context.Context, request DeleteSiteRequestObject) (DeleteSiteResponseObject, error) {
	return DeleteSite204Response{}, nil
}

func (s Server) GetSite(ctx context.Context, request GetSiteRequestObject) (GetSiteResponseObject, error) {
	return GetSite200JSONResponse{}, nil
}

func (s Server) UpdateSite(ctx context.Context, request UpdateSiteRequestObject) (UpdateSiteResponseObject, error) {
	return UpdateSite200JSONResponse{}, nil
}

func (s Server) GetSiteConfig(ctx context.Context, request GetSiteConfigRequestObject) (GetSiteConfigResponseObject, error) {
	return GetSiteConfig200JSONResponse{}, nil
}

func (s Server) ListSiteEvents(ctx context.Context, request ListSiteEventsRequestObject) (ListSiteEventsResponseObject, error) {
	return ListSiteEvents200JSONResponse{}, nil
}

func (s Server) GetGateway(ctx context.Context, request GetGatewayRequestObject) (GetGatewayResponseObject, error) {
	return GetGateway200JSONResponse{}, nil
}

func (s Server) UpdateGateway(ctx context.Context, request UpdateGatewayRequestObject) (UpdateGatewayResponseObject, error) {
	return UpdateGateway200JSONResponse{}, nil
}

func (s Server) ListPressureSensors(ctx context.Context, request ListPressureSensorsRequestObject) (ListPressureSensorsResponseObject, error) {
	return ListPressureSensors200JSONResponse{}, nil
}

func (s Server) CreatePressureSensor(ctx context.Context, request CreatePressureSensorRequestObject) (CreatePressureSensorResponseObject, error) {
	return CreatePressureSensor201JSONResponse{}, nil
}

func (s Server) DeletePressureSensor(ctx context.Context, request DeletePressureSensorRequestObject) (DeletePressureSensorResponseObject, error) {
	return DeletePressureSensor204Response{}, nil
}

func (s Server) UpdatePressureSensor(ctx context.Context, request UpdatePressureSensorRequestObject) (UpdatePressureSensorResponseObject, error) {
	return UpdatePressureSensor200JSONResponse{}, nil
}

func (s Server) ListTanks(ctx context.Context, request ListTanksRequestObject) (ListTanksResponseObject, error) {
	return ListTanks200JSONResponse{}, nil
}

func (s Server) CreateTank(ctx context.Context, request CreateTankRequestObject) (CreateTankResponseObject, error) {
	return CreateTank201JSONResponse{}, nil
}

func (s Server) DeleteTank(ctx context.Context, request DeleteTankRequestObject) (DeleteTankResponseObject, error) {
	return DeleteTank204Response{}, nil
}

func (s Server) UpdateTank(ctx context.Context, request UpdateTankRequestObject) (UpdateTankResponseObject, error) {
	return UpdateTank200JSONResponse{}, nil
}

func (s Server) GetTimeseries(ctx context.Context, request GetTimeseriesRequestObject) (GetTimeseriesResponseObject, error) {
	return GetTimeseries200JSONResponse{}, nil
}

func (s Server) ListUsers(ctx context.Context, request ListUsersRequestObject) (ListUsersResponseObject, error) {
	return ListUsers200JSONResponse{}, nil
}

func (s Server) CreateUser(ctx context.Context, request CreateUserRequestObject) (CreateUserResponseObject, error) {
	return CreateUser201JSONResponse{}, nil
}

func (s Server) DeleteUser(ctx context.Context, request DeleteUserRequestObject) (DeleteUserResponseObject, error) {
	return DeleteUser204Response{}, nil
}

func (s Server) UpdateUser(ctx context.Context, request UpdateUserRequestObject) (UpdateUserResponseObject, error) {
	return UpdateUser200JSONResponse{}, nil
}
