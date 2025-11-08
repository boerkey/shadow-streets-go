package routes

import (
	"fmt"
	"shadow-streets/controllers"
	"shadow-streets/helpers"
	"shadow-streets/middlewares"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)


func RegisterRoutes(router *gin.Engine, db *gorm.DB) {
	// Apply global throttling (90 requests per minute)
	router.Use(middlewares.ThrottleMiddleware(120, time.Minute))

	// Apply the language middleware
	router.Use(middlewares.LanguageMiddleware())
	// Create a group with "/api" prefix
	apiGroup := router.Group("/api")

	// Public route (no middleware applied)
	apiGroup.POST("/silent_auth", func(c *gin.Context) { controllers.SilentAuth(c, db) })
	apiGroup.POST("/login", func(c *gin.Context) { controllers.Login(c, db) })
	apiGroup.POST("/register", func(c *gin.Context) { controllers.Register(c, db) })

	apiGroup.GET("/get_game_config", func(c *gin.Context) { controllers.GetGameConfig(c) })
	apiGroup.GET("/get_game_streets", func(c *gin.Context) { controllers.GetGameStreets(c) })
	apiGroup.GET("/get_game_item_list", func(c *gin.Context) { controllers.GetGameItemList(c) })
	apiGroup.GET("/get_game_property_upgrades", func(c *gin.Context) { controllers.GetGamePropertyUpgrades(c) })
	apiGroup.GET("/get_game_gang_upgrades", func(c *gin.Context) { controllers.GetGameGangUpgrades(c) })
	apiGroup.GET("/get_game_missions", func(c *gin.Context) { controllers.GetGameMissions(c) })
	apiGroup.GET("/get_game_announcements", func(c *gin.Context) { controllers.GetAnnouncements(c, db) })
	apiGroup.POST("/read_game_announcement", func(c *gin.Context) { controllers.ReadAnnouncement(c, db) })
	apiGroup.POST("/vote_game_announcement", func(c *gin.Context) { controllers.VoteAnnouncement(c, db) })

	apiGroup.GET("/test_mail", func(c *gin.Context) {
		user, _ := helpers.GetUserByDeviceId("C368A529-23B9-44FB-8331-9A0156B7C021", db)
		err := helpers.PasswordResetMail(db, user)
		fmt.Println(err)
	})

	// WebSocket handler for real-time chat
	// This must be at /ws (not under /api) since clients connect to this path
	router.GET("/ws", func(c *gin.Context) {
		// Set database in context for the controller
		c.Set("db", db)
		controllers.RealtimeController(c)
	})

	// Chat API endpoints
	chatGroup := apiGroup.Group("/chat")
	chatGroup.Use(middlewares.AuthMiddleware(db))
	{
		// Get message history for a chat
		chatGroup.GET("/messages", func(c *gin.Context) {
			c.Set("db", db)
			controllers.GetChatMessages(c)
		})
	}

	// Protected routes group (with AuthMiddleware applied)
	auth := apiGroup.Group("/auth")
	auth.POST("/reset_password", func(c *gin.Context) { controllers.ResetPassword(c, db) })
	auth.Use(middlewares.AuthMiddleware(db)) // Apply middleware to the group
	{
		auth.GET("/get_user", func(c *gin.Context) { controllers.GetUser(c, db) })
		auth.POST("/update_picture", func(c *gin.Context) { controllers.UpdateUserPicture(c, db) })
		auth.POST("/update_information", func(c *gin.Context) { controllers.UpdateInformation(c, db) })
		auth.POST("/change_password", func(c *gin.Context) { controllers.ChangePassword(c, db) })
		auth.POST("/save_push_notification_id", func(c *gin.Context) { controllers.SavePushNotificationID(c, db) })
		auth.GET("/get_user_bans", func(c *gin.Context) { controllers.GetUserBans(c, db) })
		auth.POST("/delete_my_account", func(c *gin.Context) { controllers.DeleteMyAccount(c, db) })
		auth.POST("/save_user_marketing_info", func(c *gin.Context) { controllers.SaveMarketingInfo(c, db) })
		auth.GET("/get_bot_restriction", func(c *gin.Context) { controllers.GetBotRestriction(c, db) })
	}	

	// Protected routes group for /character
	characterGroup := apiGroup.Group("/character")
	characterGroup.Use(middlewares.AuthMiddleware(db))
	characterGroup.GET("/get_jobs", func(c *gin.Context) { controllers.GetUserJobs(c, db) })
	characterGroup.GET("/get_user_bonuses", func(c *gin.Context) { controllers.GetUserBonuses(c, db) })
	characterGroup.GET("/get_my_missions", func(c *gin.Context) { controllers.GetMyMissions(c, db) })


	characterGroup.Use(middlewares.StatusBlockCheckMiddleware(db))
	{
		characterGroup.POST("/choose_class", func(c *gin.Context) { controllers.ChooseClass(c, db) })
		characterGroup.POST("/do_job", func(c *gin.Context) { controllers.DoJob(c, db) })
		characterGroup.POST("/do_party_job", func(c *gin.Context) { controllers.DoPartyJob(c, db) })
		characterGroup.POST("/start_mission", func(c *gin.Context) { controllers.StartMission(c, db) })

		// Party endpoints
		characterGroup.GET("/get_my_party", func(c *gin.Context) { controllers.GetMyParty(c, db) })
		characterGroup.POST("/create_party", func(c *gin.Context) { controllers.CreateParty(c, db) })
		characterGroup.GET("/get_parties_by_job_id/:job_id", func(c *gin.Context) { controllers.GetPartiesByJobID(c, db) })
		characterGroup.GET("/get_party_details", func(c *gin.Context) { controllers.GetPartyDetails(c, db) })
		characterGroup.POST("/join_party/:party_id", func(c *gin.Context) { controllers.JoinParty(c, db) })
		characterGroup.POST("/leave_party", func(c *gin.Context) { controllers.LeaveParty(c, db) })
		characterGroup.POST("/kick_from_party", func(c *gin.Context) { controllers.KickFromParty(c, db) })
		characterGroup.POST("/change_class", func(c *gin.Context) { controllers.ChangeClass(c, db) })
	}

	propertyGroup := apiGroup.Group("/property")
	propertyGroup.Use(middlewares.StatusBlockCheckMiddleware(db))
	propertyGroup.Use(middlewares.AuthMiddleware(db))
	{
		propertyGroup.GET("/get_properties", func(c *gin.Context) { controllers.GetProperties(c, db) })
		propertyGroup.GET("/get_property_details", func(c *gin.Context) { controllers.GetPropertyDetails(c, db) })
		propertyGroup.POST("/buy_item_from_property", func(c *gin.Context) { controllers.BuyItemFromProperty(c, db) })
		propertyGroup.POST("/sell_item_to_property", func(c *gin.Context) { controllers.SellItemToProperty(c, db) })
		propertyGroup.POST("/put_item_on_sale", func(c *gin.Context) { controllers.BuyItemFromProperty(c, db) })
		propertyGroup.POST("/leave_message_to_property", func(c *gin.Context) { controllers.LeaveMessageToProperty(c, db) })
		propertyGroup.POST("/buy_property", func(c *gin.Context) { controllers.BuyProperty(c, db) })
		propertyGroup.POST("/buy_property_from_user", func(c *gin.Context) { controllers.BuyPropertyFromUser(c, db) })
		propertyGroup.POST("/change_property_name", func(c *gin.Context) { controllers.ChangePropertyName(c, db) })
		propertyGroup.POST("/add_item_to_public_inventory_for_sale", func(c *gin.Context) { controllers.AddItemToPublicInventoryForSale(c, db) })
		propertyGroup.POST("/remove_item_from_public_inventory", func(c *gin.Context) { controllers.RemoveItemFromPublicInventory(c, db) })
		propertyGroup.POST("/put_on_sale", func(c *gin.Context) { controllers.PutOnSale(c, db) })
		propertyGroup.POST("/remove_from_sale", func(c *gin.Context) { controllers.RemoveFromSale(c, db) })
		propertyGroup.POST("/buy_property_from_users", func(c *gin.Context) { controllers.BuyPropertyFromUser(c, db) })
		propertyGroup.POST("/make_upgrade", func(c *gin.Context) { controllers.MakeUpgrade(c, db) })
		propertyGroup.POST("/find_property_to_sell_item", func(c *gin.Context) { controllers.FindPropertyToSellItem(c, db) })

		propertyGroup.POST("/deposit_money_to_property", func(c *gin.Context) { controllers.DepositMoneyToProperty(c, db) })
		propertyGroup.POST("/withdraw_money_from_property", func(c *gin.Context) { controllers.WithDrawMoneyFromProperty(c, db) })
		propertyGroup.POST("/delete_property", func(c *gin.Context) { controllers.DeleteProperty(c, db) })
		propertyGroup.POST("/change_property_location", func(c *gin.Context) { controllers.ChangePropertyLocation(c, db) })

		propertyGroup.GET("/get_property_item_production_list", func(c *gin.Context) { controllers.GetPropertyItemProductionList(c, db) })
		propertyGroup.POST("/add_item_to_production", func(c *gin.Context) { controllers.AddItemToProduction(c, db) })
		propertyGroup.POST("/stop_item_production", func(c *gin.Context) { controllers.StopItemProduction(c, db) })
		propertyGroup.POST("/take_produced_item", func(c *gin.Context) { controllers.TakeProducedItem(c, db) })
		propertyGroup.POST("/take_all_produced_items", func(c *gin.Context) { controllers.TakeAllProducedItems(c, db) })
		propertyGroup.POST("/remove_item_from_production", func(c *gin.Context) { controllers.RemoveItemFromProduction(c, db) })

		// Casino routes
		propertyGroup.GET("/get_casino_details", func(c *gin.Context) { controllers.GetCasinoDetails(c, db) })
		propertyGroup.POST("/start_blackjack_bet", func(c *gin.Context) { controllers.StartBlackjackBet(c, db) })
		propertyGroup.POST("/do_blackjack_action", func(c *gin.Context) { controllers.DoNextBlackjackAction(c, db) })

		// Weapon Dealer routes
		propertyGroup.POST("/get_price_from_dealer", func(c *gin.Context) { controllers.GetPriceFromDealer(c, db) })
		propertyGroup.POST("/sell_item_to_dealer", func(c *gin.Context) { controllers.SellItemToDealer(c, db) })
		propertyGroup.POST("/disassemble_items", func(c *gin.Context) { controllers.DisassembleItems(c, db) })

		// Garage routes
		propertyGroup.POST("/craft", func(c *gin.Context) { controllers.Craft(c, db) })
		propertyGroup.POST("/set_usage_fee", func(c *gin.Context) { controllers.SetUsageFee(c, db) })

		// Auction routes
		propertyGroup.POST("/put_item_on_auction", func(c *gin.Context) { controllers.PutItemOnAuction(c, db) })
		propertyGroup.POST("/cancel_auction", func(c *gin.Context) { controllers.CancelAuction(c, db) })
		propertyGroup.POST("/bid_on_auction", func(c *gin.Context) { controllers.BidOnAuction(c, db) })
		propertyGroup.POST("/get_my_bid", func(c *gin.Context) { controllers.GetMyBid(c, db) })

	}

	itemGroup := apiGroup.Group("/item")
	itemGroup.Use(middlewares.AuthMiddleware(db))
	{
		itemGroup.POST("/use_item", func(c *gin.Context) { controllers.UseItem(c, db) })
		itemGroup.POST("/upgrade_item", func(c *gin.Context) { controllers.UpgradeItem(c, db) })
		itemGroup.POST("/get_item_upgrade_info", func(c *gin.Context) { controllers.GetItemUpgradeInfo(c, db) })
		itemGroup.POST("/delete_item", func(c *gin.Context) { controllers.DeleteItem(c, db) })
		itemGroup.POST("/get_required_materials_to_repair_item", func(c *gin.Context) { controllers.GetRequiredMaterialsToRepairItem(c, db) })
		itemGroup.POST("/repair_item", func(c *gin.Context) { controllers.RepairItem(c, db) })
		itemGroup.POST("/reroll_item_properties", func(c *gin.Context) { controllers.ReRollItemProperties(c, db) })
		itemGroup.POST("/get_reroll_cost", func(c *gin.Context) { controllers.GetReRollCost(c, db) })
	}

	confinedGroup := apiGroup.Group("/confined")
	confinedGroup.Use(middlewares.AuthMiddleware(db))
	{
		confinedGroup.GET("/get_confined_people", func(c *gin.Context) { controllers.GetConfinedPeople(c, db) })
		confinedGroup.POST("/save_confined_person",
			middlewares.StatusBlockCheckMiddleware(db),
			func(c *gin.Context) { controllers.SaveConfinedPerson(c, db) },
		)
	}

	encountersGroup := apiGroup.Group("/encounters")
	encountersGroup.Use(middlewares.AuthMiddleware(db))
	{
		encountersGroup.GET("/get_encounters", func(c *gin.Context) { controllers.GetEncounters(c, db) })
		encountersGroup.POST("/search_encountered_user",
			middlewares.StatusBlockCheckMiddleware(db),
			func(c *gin.Context) { controllers.SearchEncounteredUser(c, db) },
		)
		encountersGroup.POST("/investigate_encountered_user",
			middlewares.StatusBlockCheckMiddleware(db),
			func(c *gin.Context) { controllers.InvestigateEncounteredUser(c, db) },
		)
		encountersGroup.POST("/remove_one_encounter", func(c *gin.Context) { controllers.RemoveOneEncounter(c, db) })
		encountersGroup.POST("/remove_all_encounters", func(c *gin.Context) { controllers.RemoveAllEncounters(c, db) })
	}

	profileGroup := apiGroup.Group("/profile")
	profileGroup.Use(middlewares.AuthMiddleware(db))
	{
		profileGroup.GET("/get_user_profile", func(c *gin.Context) { controllers.GetUserProfile(c, db) })
		profileGroup.GET("/get_user_rankings", func(c *gin.Context) { controllers.GetUserRankings(c, db) })

	}

	settingsGroup := apiGroup.Group("/settings")
	settingsGroup.Use(middlewares.AuthMiddleware(db))
	{
		settingsGroup.GET("/get_settings", func(context *gin.Context) {
			controllers.GetUserSettings(context, db)
		})
		settingsGroup.POST("/update_user_lang", func(context *gin.Context) {
			controllers.UpdateUserLang(context, db)
		})
		settingsGroup.POST("/update_auto_eat", func(context *gin.Context) {
			controllers.UpdateAutoEat(context, db)
		})
		settingsGroup.POST("/update_auto_heal", func(context *gin.Context) {
			controllers.UpdateAutoHeal(context, db)
		})
		settingsGroup.POST("/update_auto_job", func(context *gin.Context) {
			controllers.UpdateAutoJob(context, db)
		})
		settingsGroup.POST("/update_auto_job_amount", func(context *gin.Context) {
			controllers.UpdateAutoJobAmount(context, db)
		})
		settingsGroup.POST("/update_auto_party_job", func(context *gin.Context) {
			controllers.UpdateAutoPartyJob(context, db)
		})
		settingsGroup.POST("/update_user_country", func(context *gin.Context) {
			controllers.UpdateUserCountry(context, db)
		})
	}

	district := apiGroup.Group("/district")
	district.Use(middlewares.AuthMiddleware(db))
	{
		district.POST("/change_district", func(c *gin.Context) { controllers.ChangeDistrict(c, db) })
		district.GET("/get_district_fight_phase", func(c *gin.Context) { controllers.GetDistrictFightPhase(c, db) })
		district.POST("/create_or_update_target_district", func(c *gin.Context) { controllers.CreateOrUpdateTargetDistrict(c, db) })
		district.GET("/get_district_details", func(c *gin.Context) { controllers.GetDistrictDetails(c, db) })
		district.POST("/get_gangs_by_target_district", func(c *gin.Context) { controllers.GetGangsByTargetDistrict(c, db) })
	}

	timeout := apiGroup.Group("/timeout")
	{
		timeout.GET("/get_user_timeout", func(c *gin.Context) { controllers.GetUserTimeout(c, db) })
	}

	gang := apiGroup.Group("/gang")
	gang.Use(middlewares.AuthMiddleware(db))
	{
		gang.GET("/get_my_gang", func(c *gin.Context) { controllers.GetMyGang(c, db) })
		gang.GET("/get_gang_details/:id", func(c *gin.Context) { controllers.GetGangDetails(c, db) })
		gang.POST("/create_gang", func(c *gin.Context) { controllers.CreateGang(c, db) })
		gang.POST("/join_gang", func(c *gin.Context) { controllers.JoinGang(c, db) })
		gang.POST("/respond_gang_application", func(c *gin.Context) { controllers.RespondGangApplication(c, db) })
		gang.POST("/leave_gang", func(c *gin.Context) { controllers.LeaveGang(c, db) })
		gang.POST("/kick_member_from_gang", func(c *gin.Context) { controllers.KickMemberFromGang(c, db) })
		gang.POST("/upgrade_gang", func(c *gin.Context) { controllers.UpgradeGang(c, db) })
		gang.POST("/change_gang_image", func(c *gin.Context) { controllers.ChangeGangImage(c, db) })
		gang.POST("/donate_money_to_gang", func(c *gin.Context) { controllers.DonateMoneyToGang(c, db) })
		gang.POST("/change_gang_leader", func(c *gin.Context) { controllers.ChangeGangLeader(c, db) })
	}

	quest := apiGroup.Group("/quest")
	quest.Use(middlewares.AuthMiddleware(db))
	{
		quest.GET("/get_user_quests", func(c *gin.Context) { controllers.GetUserQuests(c, db) })
		quest.POST("/claim_quest_rewards", func(c *gin.Context) { controllers.ClaimQuestRewards(c, db) })
	}

	communication := apiGroup.Group("/communication")
	communication.Use(middlewares.AuthMiddleware(db))
	{
		communication.GET("/get_messages", func(c *gin.Context) { controllers.GetMessages(c, db) })
		communication.GET("/delete_message/:id", func(c *gin.Context) { controllers.DeleteMessage(c, db) })
		communication.GET("/read_message/:id", func(c *gin.Context) { controllers.ReadMessage(c, db) })
		communication.POST("/apply_bot_restriction", func(c *gin.Context) { controllers.ApplyBotRestriction(c, db) })
	}

	fight := apiGroup.Group("/fights")
	fight.Use(middlewares.AuthMiddleware(db))
	{
		fight.POST("/attack",
			middlewares.StatusBlockCheckMiddleware(db),
			func(c *gin.Context) { controllers.Attack(c, db) },
		)

		fight.GET("/get_fight_list", func(c *gin.Context) { controllers.GetFightList(c, db) })

		fight.POST("/get_fight_details", func(c *gin.Context) { controllers.GetFightDetails(c, db) })

		fight.GET("/statistics/:id", func(c *gin.Context) { controllers.GetFightStatisticsCombined(c, db) })

		fight.GET("/mechanics", func(c *gin.Context) { controllers.GetFightMechanics(c, db) })
	}

	boost := apiGroup.Group("/boost")
	boost.Use(middlewares.AuthMiddleware(db))
	{
		boost.GET("/get_boost_list", func(c *gin.Context) { controllers.GetBoostList(c) })
		boost.POST("/activate_boost", func(c *gin.Context) { controllers.ActivateBoost(c, db) })
		boost.GET("/get_my_boosts", func(c *gin.Context) { controllers.GetMyBoosts(c, db) })
		boost.GET("/get_ad_ids", func(c *gin.Context) { controllers.GetAdIds(c, db) })
		boost.POST("/gain_shadow_coins_with_ad", func(c *gin.Context) { controllers.GainShadowCoinsWithAd(c, db) })

		boost.GET("/get_packs", func(c *gin.Context) { controllers.GetPacks(c, db) })
		boost.POST("/buy_pack", func(c *gin.Context) { controllers.BuyPack(c, db) })
	}

	support := apiGroup.Group("/support")
	support.Use(middlewares.AuthMiddleware(db))
	{
		support.GET("/get_my_tickets", func(c *gin.Context) { controllers.GetMyTickets(c, db) })
		support.POST("/create_ticket", func(c *gin.Context) { controllers.CreateTicket(c, db) })
		support.POST("/answer_ticket", func(c *gin.Context) { controllers.AnswerTicket(c, db) })
		support.POST("/change_ticket_status", func(c *gin.Context) { controllers.ChangeTicketStatus(c, db) })
		support.GET("/get_all_reports", func(c *gin.Context) { controllers.GetAllReports(c, db) })
		support.POST("/create_report", func(c *gin.Context) { controllers.CreateReport(c, db) })
		support.POST("/take_action_on_report", func(c *gin.Context) { controllers.TakeActionOnReport(c, db) })
	}

	purchase := apiGroup.Group("/purchase")
	purchase.Use(middlewares.AuthMiddleware(db))
	{
		purchase.GET("/get_product_list", func(c *gin.Context) { controllers.GetProductList(c, db) })
	}

	cosmetic := apiGroup.Group("/cosmetics")
	cosmetic.Use(middlewares.AuthMiddleware(db))
	{
		cosmetic.GET("/get_cosmetics_list", func(c *gin.Context) { controllers.GetCosmeticsList(c, db) })
		cosmetic.POST("/buy_cosmetic", func(c *gin.Context) { controllers.BuyCosmetic(c, db) })
		cosmetic.POST("/activate_avatar_frame", func(c *gin.Context) { controllers.ActivateAvatarFrame(c, db) })
	}

	guard := apiGroup.Group("/guard")
	guard.Use(middlewares.AuthMiddleware(db))
	{
		guard.GET("/get_guards", func(c *gin.Context) { controllers.GetGuards(c, db) })
		guard.POST("/buy_guard", func(c *gin.Context) { controllers.BuyGuard(c, db) })
		guard.POST("/upgrade_guard", func(c *gin.Context) { controllers.UpgradeGuard(c, db) })
		guard.POST("/update_guard_task", func(c *gin.Context) { controllers.UpdateGuardTask(c, db) })
		guard.POST("/update_guard_name", func(c *gin.Context) { controllers.UpdateGuardName(c, db) })
		guard.POST("/update_guard_image", func(c *gin.Context) { controllers.UpdateGuardImage(c, db) })
		guard.POST("/switch_auto_eat", func(c *gin.Context) { controllers.SwitchAutoEat(c, db) })
		guard.POST("/reset_statistics", func(c *gin.Context) { controllers.ResetStatistics(c, db) })
	}

	faq := apiGroup.Group("/faq")
	faq.GET("/get_faq", func(c *gin.Context) { controllers.GetFaq(c) })

	// Special Runs API Group
	specialRun := apiGroup.Group("/special_run")
	specialRun.Use(middlewares.AuthMiddleware(db))
	{
		// Get available difficulties, categories, and current special run (no status check needed)
		specialRun.GET("/get_list", func(c *gin.Context) {
			controllers.GetSpecialRunList(c, db)
		})
		
		// Actions that require status check (not in jail/hospital)
		specialRun.POST("/start",
			middlewares.StatusBlockCheckMiddleware(db),
			func(c *gin.Context) {
				controllers.StartSpecialRun(c, db)
			},
		)
		
		specialRun.POST("/make_choice",
			middlewares.StatusBlockCheckMiddleware(db),
			func(c *gin.Context) {
				controllers.MakeSpecialRunChoice(c, db)
			},
		)
	}

	groupFight := apiGroup.Group("/group_fight")
	groupFight.Use(middlewares.AuthMiddleware(db))
	{
		groupFight.GET("/get_group_fights", func(c *gin.Context) { controllers.GetGroupFights(c, db) })
		groupFight.POST("/get_group_fight_details", func(c *gin.Context) { controllers.GetGroupFightDetails(c, db) })	
		groupFight.GET("/get_active_group_fights_in_current_district", func(c *gin.Context) { controllers.GetActiveGroupFightsInCurrentDistrict(c, db) })
		groupFight.POST("/join_group_fight", func(c *gin.Context) { controllers.JoinGroupFight(c, db) })
	}

	// --- RevenueCat Webhook --- //
	// Important: This should ideally NOT be under the /api prefix if the webhook URL
	// configured in RevenueCat is just /webhooks/revenuecat
	// We'll define it outside the apiGroup for clarity.
	rcSecret := controllers.GetRevenueCatSecret()
	if rcSecret == "" {
		// Use panic in development/startup if the secret is essential
		// In production, maybe log a fatal error or handle it gracefully
		panic("REVENUECAT_WEBHOOK_SECRET environment variable not set")
	}
	webhookGroup := router.Group("/webhooks")
	webhookGroup.Use(controllers.RevenueCatAuthMiddleware(rcSecret))
	{
		// Pass the DB instance to the handler
		webhookGroup.POST("/revenuecat", func(c *gin.Context) {
			controllers.HandleRevenueCatWebhook(c, db)
		})
	}

}
