package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/eventbridge"
	ebtypes "github.com/aws/aws-sdk-go-v2/service/eventbridge/types"
	"github.com/google/uuid"
	"github.com/metamedica/metamedica-auth-typesense/internal/domain"
)

const (
	localStackURL = "http://localhost:4566"
	region        = "us-east-1"
	eventBusName  = "metamedica-events"
)

func main() {
	ctx := context.Background()

	// 1. Setup AWS Client
	customResolver := aws.EndpointResolverWithOptionsFunc(func(service, region string, options ...interface{}) (aws.Endpoint, error) {
		return aws.Endpoint{
			PartitionID:   "aws",
			URL:           localStackURL,
			SigningRegion: region,
		}, nil
	})

	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(region),
		config.WithEndpointResolverWithOptions(customResolver),
		config.WithCredentialsProvider(aws.CredentialsProviderFunc(func(ctx context.Context) (aws.Credentials, error) {
			return aws.Credentials{
				AccessKeyID:     "test",
				SecretAccessKey: "test",
				SessionToken:    "test",
				Source:          "HardcodedCredentials",
			}, nil
		})),
	)
	if err != nil {
		log.Fatalf("Unable to load SDK config: %v", err)
	}

	ebClient := eventbridge.NewFromConfig(cfg)

	// ensure event bus exists
	_, err = ebClient.CreateEventBus(ctx, &eventbridge.CreateEventBusInput{
		Name: aws.String(eventBusName),
	})
	if err != nil {
		log.Printf("Note: EventBus creation might have failed or already exists: %v", err)
	}

	// 2. Publish TenantProvisioned Event
	tenantID := "d41680d2-432a-4a25-83e8-540700c25a4e"
	log.Printf("Using Fixed Tenant ID for dev: %s", tenantID)

	tenant := domain.Tenant{
		ID:       tenantID,
		Name:     "Metamedica General Hospital",
		IsActive: true,
		SecurityConfig: domain.SecurityConfig{
			MFAEnforcementStatus: domain.MFARequired,
		},
	}
	// Correctly wrapping in "tenant" key as expected by the new logic
	detailPayload := domain.TenantEventDetail{
		Tenant: tenant,
	}

	detailBytes, _ := json.Marshal(detailPayload)

	_, err = ebClient.PutEvents(ctx, &eventbridge.PutEventsInput{
		Entries: []ebtypes.PutEventsRequestEntry{
			{
				Source:       aws.String("com.metamedica.auth"),
				DetailType:   aws.String("TenantProvisioned"),
				Detail:       aws.String(string(detailBytes)),
				EventBusName: aws.String(eventBusName),
				Time:         aws.Time(time.Now()),
			},
		},
	})
	if err != nil {
		log.Fatalf("Failed to put event: %v", err)
	}
	log.Println("Event TenantProvisioned published successfully.")

	// Wait a bit
	time.Sleep(2 * time.Second)

	// 3. Publish TenantDeleted Event
	log.Printf("Publishing TenantDeleted for ID: %s", tenantID)

	deletePayload := domain.TenantDeletedEventDetail{
		TenantID: tenantID,
	}
	deleteBytes, _ := json.Marshal(deletePayload)

	_, err = ebClient.PutEvents(ctx, &eventbridge.PutEventsInput{
		Entries: []ebtypes.PutEventsRequestEntry{
			{
				Source:       aws.String("com.metamedica.auth"),
				DetailType:   aws.String("TenantDeleted"),
				Detail:       aws.String(string(deleteBytes)),
				EventBusName: aws.String(eventBusName),
				Time:         aws.Time(time.Now()),
			},
		},
	})
	if err != nil {
		log.Fatalf("Failed to put event: %v", err)
	}
	log.Println("Event TenantDeleted published successfully.")

	// 4. Publish RoleCreated Event
	roleID := uuid.New().String()
	log.Printf("Publishing RoleCreated for ID: %s", roleID)

	role := domain.Role{
		ID:          roleID,
		Name:        "Clinical Administrator",
		Description: "Full access to clinical records and user management",
		Permissions: []string{"patient:read", "patient:write", "user:manage", "report:view"},
		TenantID:    tenantID, // Associated with the tenant we just created
	}

	roleEventDetail := domain.RoleEventDetail{Role: role}
	roleBytes, _ := json.Marshal(roleEventDetail)

	_, err = ebClient.PutEvents(ctx, &eventbridge.PutEventsInput{
		Entries: []ebtypes.PutEventsRequestEntry{
			{
				Source:       aws.String("com.metamedica.auth"),
				DetailType:   aws.String("RoleCreated"),
				Detail:       aws.String(string(roleBytes)),
				EventBusName: aws.String(eventBusName),
				Time:         aws.Time(time.Now()),
			},
		},
	})
	if err != nil {
		log.Printf("Failed to put RoleCreated event: %v", err)
	} else {
		log.Println("Event RoleCreated published successfully.")
	}

	// 4.1 Publish Global Role (System Admin)
	globalRoleID := uuid.New().String()
	log.Printf("Publishing Global RoleCreated for ID: %s", globalRoleID)
	globalRole := domain.Role{
		ID:          globalRoleID,
		Name:        "Global System Admin",
		Description: "Super admin with global access",
		Permissions: []string{"*"},
		TenantID:    "", // Empty to signify global
	}
	globalRoleBytes, _ := json.Marshal(domain.RoleEventDetail{Role: globalRole})
	ebClient.PutEvents(ctx, &eventbridge.PutEventsInput{
		Entries: []ebtypes.PutEventsRequestEntry{{
			Source:       aws.String("com.metamedica.auth"),
			DetailType:   aws.String("RoleCreated"),
			Detail:       aws.String(string(globalRoleBytes)),
			EventBusName: aws.String(eventBusName),
			Time:         aws.Time(time.Now()),
		}},
	})
	log.Println("Global RoleCreated event published.")

	time.Sleep(1 * time.Second)

	// 5. Publish RoleDeleted Event (SKIPPED FOR VERIFICATION)
	/*
		log.Printf("Publishing RoleDeleted for ID: %s", roleID)
		roleDelDetail := domain.RoleDeletedEventDetail{RoleID: roleID, TenantID: tenantID}
		roleDelBytes, _ := json.Marshal(roleDelDetail)

		_, err = ebClient.PutEvents(ctx, &eventbridge.PutEventsInput{
			Entries: []ebtypes.PutEventsRequestEntry{
				{
					Source:       aws.String("com.metamedica.auth"),
					DetailType:   aws.String("RoleDeleted"),
					Detail:       aws.String(string(roleDelBytes)),
					EventBusName: aws.String(eventBusName),
					Time:         aws.Time(time.Now()),
				},
			},
		})
		if err != nil {
			log.Printf("Failed to put RoleDeleted event: %v", err)
		} else {
			log.Println("Event RoleDeleted published successfully.")
		}
		log.Println("Event RoleDeleted published successfully.")
	*/

	// 6. Publish GroupCreated Event
	groupID := uuid.New().String()
	// Pre-generate UserID to link it to the group
	userID := uuid.New().String()
	log.Printf("Publishing GroupCreated for ID: %s", groupID)

	group := domain.Group{
		ID:          groupID,
		Name:        "Cardiology Department",
		Description: "Medical staff in Cardiology",
		TenantID:    tenantID,
		UserIDs:     []string{userID, "user-102", "user-205"},
	}

	groupEventDetail := domain.GroupEventDetail{Group: group}
	groupBytes, _ := json.Marshal(groupEventDetail)

	_, err = ebClient.PutEvents(ctx, &eventbridge.PutEventsInput{
		Entries: []ebtypes.PutEventsRequestEntry{
			{
				Source:       aws.String("com.metamedica.auth"),
				DetailType:   aws.String("GroupCreated"),
				Detail:       aws.String(string(groupBytes)),
				EventBusName: aws.String(eventBusName),
				Time:         aws.Time(time.Now()),
			},
		},
	})
	if err != nil {
		log.Printf("Failed to put GroupCreated event: %v", err)
	} else {
		log.Println("Event GroupCreated published successfully.")
	}

	time.Sleep(1 * time.Second)

	// 7. Publish GroupDeleted Event (SKIPPED FOR VERIFICATION)
	/*
		log.Printf("Publishing GroupDeleted for ID: %s", groupID)
		groupDelDetail := domain.GroupDeletedEventDetail{GroupID: groupID, TenantID: tenantID}
		groupDelBytes, _ := json.Marshal(groupDelDetail)

		_, err = ebClient.PutEvents(ctx, &eventbridge.PutEventsInput{
			Entries: []ebtypes.PutEventsRequestEntry{
				{
					Source:       aws.String("com.metamedica.auth"),
					DetailType:   aws.String("GroupDeleted"),
					Detail:       aws.String(string(groupDelBytes)),
					EventBusName: aws.String(eventBusName),
					Time:         aws.Time(time.Now()),
				},
			},
		})
		if err != nil {
			log.Printf("Failed to put GroupDeleted event: %v", err)
		} else {
			log.Println("Event GroupDeleted published successfully.")
		}
	*/

	// 8. Publish User Events Scenario
	// userID := uuid.New().String() // Already generated in step 6
	// A. Register User (Stephen Strange - Active, MFA)
	user := domain.User{
		ID:              userID,
		Email:           "dr.strange@metamedica.com",
		FirstName:       "Stephen",
		LastName:        "Strange",
		TenantID:        tenantID,
		IsEnabled:       true,
		Status:          "ACTIVE",
		MFAEnabled:      true,
		IsSuperAdmin:    false,
		IsEmailVerified: true,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	userBytes, _ := json.Marshal(domain.UserRegisteredEventDetail{User: user})
	ebClient.PutEvents(ctx, &eventbridge.PutEventsInput{
		Entries: []ebtypes.PutEventsRequestEntry{{
			Source:       aws.String("com.metamedica.auth"),
			DetailType:   aws.String("UserRegisteredEvent"),
			Detail:       aws.String(string(userBytes)),
			EventBusName: aws.String(eventBusName),
			Time:         aws.Time(time.Now()),
		}},
	})
	log.Println("Event UserRegisteredEvent published (Dr. Strange).")

	// B. Register User (Tony Stark - Super Admin, Active)
	tonyID := uuid.New().String()
	tony := domain.User{
		ID:              tonyID,
		Email:           "tony.stark@stark.com",
		FirstName:       "Tony",
		LastName:        "Stark",
		TenantID:        tenantID,
		IsEnabled:       true,
		Status:          "ACTIVE",
		MFAEnabled:      true,
		IsSuperAdmin:    true,
		IsEmailVerified: true,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	tonyBytes, _ := json.Marshal(domain.UserRegisteredEventDetail{User: tony})
	ebClient.PutEvents(ctx, &eventbridge.PutEventsInput{
		Entries: []ebtypes.PutEventsRequestEntry{{
			Source:       aws.String("com.metamedica.auth"),
			DetailType:   aws.String("UserRegisteredEvent"),
			Detail:       aws.String(string(tonyBytes)),
			EventBusName: aws.String(eventBusName),
			Time:         aws.Time(time.Now()),
		}},
	})
	log.Println("Event UserRegisteredEvent published (Tony Stark).")

	// C. Register User (Wanda Maximoff - Disabled)
	wandaID := uuid.New().String()
	wanda := domain.User{
		ID:              wandaID,
		Email:           "wanda@metamedica.com",
		FirstName:       "Wanda",
		LastName:        "Maximoff",
		TenantID:        tenantID,
		IsEnabled:       false,
		Status:          "DISABLED",
		MFAEnabled:      false,
		IsSuperAdmin:    false,
		IsEmailVerified: true,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	wandaBytes, _ := json.Marshal(domain.UserRegisteredEventDetail{User: wanda})
	ebClient.PutEvents(ctx, &eventbridge.PutEventsInput{
		Entries: []ebtypes.PutEventsRequestEntry{{
			Source:       aws.String("com.metamedica.auth"),
			DetailType:   aws.String("UserRegisteredEvent"),
			Detail:       aws.String(string(wandaBytes)),
			EventBusName: aws.String(eventBusName),
			Time:         aws.Time(time.Now()),
		}},
	})
	log.Println("Event UserRegisteredEvent published (Wanda Maximoff).")

	// D. Register User (Peter Parker - Pending Setup)
	peterID := uuid.New().String()
	peter := domain.User{
		ID:              peterID,
		Email:           "peter.parker@metamedica.com",
		FirstName:       "Peter",
		LastName:        "Parker",
		TenantID:        tenantID,
		IsEnabled:       true,
		Status:          "PENDING_SETUP",
		MFAEnabled:      false,
		IsSuperAdmin:    false,
		IsEmailVerified: false,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	peterBytes, _ := json.Marshal(domain.UserRegisteredEventDetail{User: peter})
	ebClient.PutEvents(ctx, &eventbridge.PutEventsInput{
		Entries: []ebtypes.PutEventsRequestEntry{{
			Source:       aws.String("com.metamedica.auth"),
			DetailType:   aws.String("UserRegisteredEvent"),
			Detail:       aws.String(string(peterBytes)),
			EventBusName: aws.String(eventBusName),
			Time:         aws.Time(time.Now()),
		}},
	})
	log.Println("Event UserRegisteredEvent published (Peter Parker).")

	time.Sleep(1 * time.Second)

	// B. Add Role
	roleBytes, _ = json.Marshal(domain.UserRoleEventDetail{UserID: userID, RoleID: roleID})
	ebClient.PutEvents(ctx, &eventbridge.PutEventsInput{
		Entries: []ebtypes.PutEventsRequestEntry{{
			Source:       aws.String("com.metamedica.auth"),
			DetailType:   aws.String("UserRoleAddedEvent"),
			Detail:       aws.String(string(roleBytes)),
			EventBusName: aws.String(eventBusName),
			Time:         aws.Time(time.Now()),
		}},
	})
	log.Println("Event UserRoleAddedEvent published.")
	time.Sleep(500 * time.Millisecond)

	// C. MFA Enrolled
	mfaBytes, _ := json.Marshal(domain.UserMFAEventDetail{UserID: userID})
	ebClient.PutEvents(ctx, &eventbridge.PutEventsInput{
		Entries: []ebtypes.PutEventsRequestEntry{{
			Source:       aws.String("com.metamedica.auth"),
			DetailType:   aws.String("UserMFAEnrolledEvent"),
			Detail:       aws.String(string(mfaBytes)),
			EventBusName: aws.String(eventBusName),
			Time:         aws.Time(time.Now()),
		}},
	})
	log.Println("Event UserMFAEnrolledEvent published.")
	time.Sleep(500 * time.Millisecond)

	// D. Login
	loginBytes, _ := json.Marshal(domain.UserSessionAuthorizedEventDetail{UserID: userID, Timestamp: time.Now()})
	ebClient.PutEvents(ctx, &eventbridge.PutEventsInput{
		Entries: []ebtypes.PutEventsRequestEntry{{
			Source:       aws.String("com.metamedica.auth"),
			DetailType:   aws.String("user.session.authorized"),
			Detail:       aws.String(string(loginBytes)),
			EventBusName: aws.String(eventBusName),
			Time:         aws.Time(time.Now()),
		}},
	})
	log.Println("Event user.session.authorized published.")
	log.Println("Event user.session.authorized published.")

	// 9. Publish Client Events Scenario
	clientID := uuid.New().String()
	log.Printf("Publishing Client Events for ID: %s", clientID)

	// A. Create Client
	client := domain.Client{
		ID:                  clientID,
		ClientID:            "portal-web-app",
		Name:                "Patient Portal Web",
		TenantID:            tenantID,
		Type:                "SPA", // Defaulting to SPA for test
		AllowedCallbackURLs: []string{"http://localhost:3000"},
		IsActive:            true,
		Trusted:             true,
	}
	clientBytes, _ := json.Marshal(domain.ClientEventDetail{Client: client})
	ebClient.PutEvents(ctx, &eventbridge.PutEventsInput{
		Entries: []ebtypes.PutEventsRequestEntry{{
			Source:       aws.String("com.metamedica.auth"),
			DetailType:   aws.String("ClientCreated"),
			Detail:       aws.String(string(clientBytes)),
			EventBusName: aws.String(eventBusName),
			Time:         aws.Time(time.Now()),
		}},
	})
	log.Println("Event ClientCreated published.")
	time.Sleep(500 * time.Millisecond)

	// B. Disable Client (Status Changed)
	client.IsActive = false
	clientBytes, _ = json.Marshal(domain.ClientEventDetail{Client: client})
	ebClient.PutEvents(ctx, &eventbridge.PutEventsInput{
		Entries: []ebtypes.PutEventsRequestEntry{{
			Source:       aws.String("com.metamedica.auth"),
			DetailType:   aws.String("ClientStatusChanged"),
			Detail:       aws.String(string(clientBytes)),
			EventBusName: aws.String(eventBusName),
			Time:         aws.Time(time.Now()),
		}},
	})
	log.Println("Event ClientStatusChanged published.")
	time.Sleep(500 * time.Millisecond)

	// C. Delete Client (SKIPPED FOR VERIFICATION)
	/*
		clientDelBytes, _ := json.Marshal(domain.ClientDeletedEventDetail{ClientID: clientID, TenantID: tenantID})
		ebClient.PutEvents(ctx, &eventbridge.PutEventsInput{
			Entries: []ebtypes.PutEventsRequestEntry{{
				Source:       aws.String("com.metamedica.auth"),
				DetailType:   aws.String("ClientDeleted"),
				Detail:       aws.String(string(clientDelBytes)),
				EventBusName: aws.String(eventBusName),
				Time:         aws.Time(time.Now()),
			}},
		})
		log.Println("Event ClientDeleted published.")
	*/
}
