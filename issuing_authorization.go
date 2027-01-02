//
//
// File generated from our OpenAPI spec
//
//

package stripe

import (
	"encoding/json"
	"github.com/shopspring/decimal"
)

// How the card details were provided.
type IssuingAuthorizationAuthorizationMethod string

// List of values that IssuingAuthorizationAuthorizationMethod can take
const (
	IssuingAuthorizationAuthorizationMethodChip        IssuingAuthorizationAuthorizationMethod = "chip"
	IssuingAuthorizationAuthorizationMethodContactless IssuingAuthorizationAuthorizationMethod = "contactless"
	IssuingAuthorizationAuthorizationMethodKeyedIn     IssuingAuthorizationAuthorizationMethod = "keyed_in"
	IssuingAuthorizationAuthorizationMethodOnline      IssuingAuthorizationAuthorizationMethod = "online"
	IssuingAuthorizationAuthorizationMethodSwipe       IssuingAuthorizationAuthorizationMethod = "swipe"
)

// The cardholder account type affected by this authorization.
type IssuingAuthorizationBalanceResponseAccountType string

// List of values that IssuingAuthorizationBalanceResponseAccountType can take
const (
	IssuingAuthorizationBalanceResponseAccountTypeChecking  IssuingAuthorizationBalanceResponseAccountType = "checking"
	IssuingAuthorizationBalanceResponseAccountTypeCredit    IssuingAuthorizationBalanceResponseAccountType = "credit"
	IssuingAuthorizationBalanceResponseAccountTypeDefault   IssuingAuthorizationBalanceResponseAccountType = "default"
	IssuingAuthorizationBalanceResponseAccountTypeOther     IssuingAuthorizationBalanceResponseAccountType = "other"
	IssuingAuthorizationBalanceResponseAccountTypeSavings   IssuingAuthorizationBalanceResponseAccountType = "savings"
	IssuingAuthorizationBalanceResponseAccountTypeUniversal IssuingAuthorizationBalanceResponseAccountType = "universal"
)

// Whether the card was present at the point of sale for the authorization.
type IssuingAuthorizationCardPresence string

// List of values that IssuingAuthorizationCardPresence can take
const (
	IssuingAuthorizationCardPresenceNotPresent IssuingAuthorizationCardPresence = "not_present"
	IssuingAuthorizationCardPresencePresent    IssuingAuthorizationCardPresence = "present"
)

type IssuingAuthorizationEnrichedMerchantDataMerchantDataSource string

// List of values that IssuingAuthorizationEnrichedMerchantDataMerchantDataSource can take
const (
	IssuingAuthorizationEnrichedMerchantDataMerchantDataSourceSpade IssuingAuthorizationEnrichedMerchantDataMerchantDataSource = "spade"
)

// Most specific value of the seller's category.
type IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID string

// List of values that IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID can take
const (
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAccessories                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "accessories"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAccountingAndBookkeeping          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "accounting_and_bookkeeping"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAcupuncture                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "acupuncture"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAdministrativeServices            IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "administrative_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAdultEntertainment                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "adult_entertainment"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAdultRetail                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "adult_retail"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAdvertisingAndMarketing           IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "advertising_and_marketing"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAdvertisingTechnology             IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "advertising_technology"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAgriculturalTechnology            IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "agricultural_technology"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAgricultureAndForestry            IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "agriculture_and_forestry"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAirlinesAndAviation               IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "airlines_and_aviation"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAlternativeMedicine               IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "alternative_medicine"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAlternativeRentals                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "alternative_rentals"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAnesthesiologists                 IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "anesthesiologists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAntiques                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "antiques"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAquaticTransportation             IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "aquatic_transportation"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDArcadesAndAmusementParks          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "arcades_and_amusement_parks"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDArtDealersAndGalleries            IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "art_dealers_and_galleries"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDArtsAndHobbies                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "arts_and_hobbies"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAtms                              IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "atms"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAuctions                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "auctions"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAutoPartsAndSupplies              IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "auto_parts_and_supplies"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAutoSmogChecks                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "auto_smog_checks"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAutoTires                         IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "auto_tires"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAutoTransmission                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "auto_transmission"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAutomotiveDealerships             IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "automotive_dealerships"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAutomotiveRetail                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "automotive_retail"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDAutomotiveServices                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "automotive_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDBakeries                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "bakeries"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDBankingAndFinance                 IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "banking_and_finance"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDBars                              IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "bars"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDBeautySpasAndSalons               IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "beauty_spas_and_salons"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDBeerWineAndSpirits                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "beer_wine_and_spirits"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDBenefits                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "benefits"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDBicycles                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "bicycles"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDBilliardsAndPool                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "billiards_and_pool"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDBiotechnology                     IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "biotechnology"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDBloodBanksAndCenters              IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "blood_banks_and_centers"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDBoatDealers                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "boat_dealers"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDBookstores                        IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "bookstores"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDBowling                           IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "bowling"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDBreweriesDistilleriesAndWineries  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "breweries_distilleries_and_wineries"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDBusinessBrokersAndFranchises      IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "business_brokers_and_franchises"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDBusinessServices                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "business_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDButchers                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "butchers"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDBuyNowPayLater                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "buy_now_pay_later"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCafes                             IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "cafes"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCandyShops                        IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "candy_shops"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCannabisDispensary                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "cannabis_dispensary"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCarAppraisers                     IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "car_appraisers"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCarWashAndDetail                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "car_wash_and_detail"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCardiologists                     IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "cardiologists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCardsAndStationery                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "cards_and_stationery"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCasinosAndGambling                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "casinos_and_gambling"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCatering                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "catering"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCharity                           IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "charity"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDChildcare                         IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "childcare"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDChildrenSClothing                 IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "children_s_clothing"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDChildrenSRetail                   IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "children_s_retail"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDChiropractors                     IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "chiropractors"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCircusesAndCarnivals              IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "circuses_and_carnivals"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCleaning                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "cleaning"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDClothingAndAccessories            IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "clothing_and_accessories"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDClothingServices                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "clothing_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCommercialSupplies                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "commercial_supplies"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCommunicationSoftware             IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "communication_software"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDComputersAndElectronics           IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "computers_and_electronics"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDConstructionAndHomeImprovement    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "construction_and_home_improvement"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDConstructionSupplies              IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "construction_supplies"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDContractors                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "contractors"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDConvenienceStores                 IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "convenience_stores"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCosmetics                         IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "cosmetics"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCostumes                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "costumes"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCounselingAndTherapy              IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "counseling_and_therapy"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCouriers                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "couriers"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCoworkingSpaces                   IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "coworking_spaces"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCreative                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "creative"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCreativeSoftware                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "creative_software"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCreditReporting                   IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "credit_reporting"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCrm                               IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "crm"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCrowdfunding                      IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "crowdfunding"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDCryptocurrency                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "cryptocurrency"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDDanceHallsAndSaloons              IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "dance_halls_and_saloons"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDDeliveryServices                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "delivery_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDDentists                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "dentists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDDepartmentStores                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "department_stores"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDDermatologists                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "dermatologists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDDesignTechnology                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "design_technology"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDDeveloperTools                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "developer_tools"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDDigitalMoneyMovement              IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "digital_money_movement"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDDiscountStores                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "discount_stores"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDEducation                         IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "education"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDEducationalTechnology             IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "educational_technology"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDElectricVehicleCharging           IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "electric_vehicle_charging"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDEmergencyServices                 IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "emergency_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDEmploymentServices                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "employment_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDEnterpriseSoftware                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "enterprise_software"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDEntertainment                     IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "entertainment"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDEnts                              IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "ents"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDEnvironmentalTechnology           IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "environmental_technology"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDEquipmentRentals                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "equipment_rentals"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDEventsAndEventPlanning            IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "events_and_event_planning"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDEyewear                           IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "eyewear"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDFairgroundsAndRodeos              IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "fairgrounds_and_rodeos"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDFamilyMedicine                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "family_medicine"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDFastFood                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "fast_food"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDFertility                         IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "fertility"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDFinancialManagementSoftware       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "financial_management_software"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDFinancialPlanningAndInvestments   IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "financial_planning_and_investments"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDFinancialTechnology               IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "financial_technology"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDFishmongers                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "fishmongers"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDFleaMarkets                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "flea_markets"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDFleet                             IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "fleet"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDFlorists                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "florists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDFoodAndDrink                      IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "food_and_drink"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDFoodDeliveryServices              IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "food_delivery_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDFoodTrucks                        IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "food_trucks"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDFuelDealers                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "fuel_dealers"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDFuneralServices                   IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "funeral_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDFurniture                         IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "furniture"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDGasStations                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "gas_stations"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDGastroenterologists               IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "gastroenterologists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDGeneralGoods                      IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "general_goods"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDGeneralSurgery                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "general_surgery"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDGiftAndNovelty                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "gift_and_novelty"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDGovernment                        IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "government"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDGroceryDeliveryServices           IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "grocery_delivery_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDGymsHealthAndFitnessCenters       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "gyms_health_and_fitness_centers"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDHairRemoval                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "hair_removal"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDHairSalonsAndBarbers              IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "hair_salons_and_barbers"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDHardware                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "hardware"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDHardwareAndHomeImprovement        IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "hardware_and_home_improvement"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDHospitalsClinicsAndMedicalCenters IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "hospitals_clinics_and_medical_centers"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDHouseholdServices                 IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "household_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDHRPlatform                        IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "hr_platform"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDImmigration                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "immigration"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDImportAndExport                   IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "import_and_export"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDIndustrialAndEnergy               IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "industrial_and_energy"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDInflightInternetAndEntertainment  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "inflight_internet_and_entertainment"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDInsurance                         IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "insurance"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDInternalMedicine                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "internal_medicine"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDInternet                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "internet"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDJewelryAndWatches                 IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "jewelry_and_watches"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDLandmarks                         IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "landmarks"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDLaundryAndGarmentServices         IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "laundry_and_garment_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDLawnAndGarden                     IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "lawn_and_garden"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDLegalServices                     IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "legal_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDLegalTechnology                   IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "legal_technology"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDLending                           IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "lending"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDLingerie                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "lingerie"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDLodging                           IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "lodging"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDLuggage                           IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "luggage"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDMaintenanceAndRepair              IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "maintenance_and_repair"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDManicuresAndPedicures             IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "manicures_and_pedicures"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDManufacturing                     IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "manufacturing"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDMarina                            IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "marina"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDMarineSupplies                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "marine_supplies"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDMarketingSoftware                 IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "marketing_software"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDMassageClinicsAndTherapists       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "massage_clinics_and_therapists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDMedia                             IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "media"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDMedicalAndHealthcareServices      IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "medical_and_healthcare_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDMedicalSuppliesAndLabs            IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "medical_supplies_and_labs"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDMenSClothing                      IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "men_s_clothing"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDMentalHealthProfessionals         IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "mental_health_professionals"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDMobileApplications                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "mobile_applications"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDMotorcycleMopedAndScooterRepair   IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "motorcycle_moped_and_scooter_repair"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDMuseums                           IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "museums"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDMusicalInstruments                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "musical_instruments"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDNeurologists                      IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "neurologists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDNewsAndMagazines                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "news_and_magazines"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDNewsstands                        IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "newsstands"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDNutritionists                     IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "nutritionists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDObstetriciansAndGynecologists     IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "obstetricians_and_gynecologists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDOfficeSupplies                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "office_supplies"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDOilAndGas                         IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "oil_and_gas"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDOncologists                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "oncologists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDOnlineMarketplace                 IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "online_marketplace"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDOphthalmologists                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "ophthalmologists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDOptometrists                      IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "optometrists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDOrganizations                     IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "organizations"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDOrthopedicSurgeons                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "orthopedic_surgeons"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDOther                             IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "other"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDOutlets                           IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "outlets"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPackaging                         IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "packaging"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPaper                             IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "paper"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDParking                           IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "parking"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDParksAndOutdoors                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "parks_and_outdoors"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPartyCenters                      IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "party_centers"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPathologists                      IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "pathologists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPawnShops                         IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "pawn_shops"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPediatricians                     IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "pediatricians"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPetGrooming                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "pet_grooming"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPetServices                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "pet_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPets                              IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "pets"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPharmacies                        IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "pharmacies"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPhotography                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "photography"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPhysicalTherapy                   IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "physical_therapy"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPiercings                         IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "piercings"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPlasticSurgeons                   IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "plastic_surgeons"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPodiatrists                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "podiatrists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPregnancyAndSexualHealth          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "pregnancy_and_sexual_health"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDProfessionalServices              IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "professional_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPropertyManagement                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "property_management"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPsychiatrists                     IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "psychiatrists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPsychicsAndAstrologers            IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "psychics_and_astrologers"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPsychologists                     IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "psychologists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPublicServices                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "public_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPublicTransportation              IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "public_transportation"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDPublishingSoftware                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "publishing_software"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDRadiologists                      IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "radiologists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDRails                             IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "rails"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDRealEstate                        IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "real_estate"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDRecreation                        IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "recreation"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDReligious                         IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "religious"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDRenewableEnergy                   IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "renewable_energy"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDRespiratory                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "respiratory"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDRestaurants                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "restaurants"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDRetail                            IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "retail"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDRideShares                        IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "ride_shares"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDSalesEnablementSoftware           IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "sales_enablement_software"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDSecurityAndPrivacy                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "security_and_privacy"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDSecurityAndSafety                 IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "security_and_safety"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDServices                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDShippingAndFreight                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "shipping_and_freight"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDShoes                             IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "shoes"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDSkinCare                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "skin_care"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDSocialClubs                       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "social_clubs"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDSoftware                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "software"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDSoftwareEngineering               IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "software_engineering"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDSpas                              IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "spas"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDSpecialistPhysicans               IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "specialist_physicans"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDSpecialtyClothingAndAccessories   IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "specialty_clothing_and_accessories"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDSpecialtyFoods                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "specialty_foods"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDSpecialtyGroceries                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "specialty_groceries"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDSpecialtyRetail                   IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "specialty_retail"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDSportingGoods                     IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "sporting_goods"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDStorage                           IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "storage"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDStreamingServices                 IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "streaming_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDSupermarketsAndGroceryStores      IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "supermarkets_and_grocery_stores"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDSwimwear                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "swimwear"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTailors                           IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "tailors"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTanningSalons                     IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "tanning_salons"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTattoos                           IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "tattoos"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTaxes                             IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "taxes"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTaxiAndLimousines                 IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "taxi_and_limousines"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTechnology                        IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "technology"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTelecommunications                IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "telecommunications"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTelevision                        IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "television"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTextiles                          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "textiles"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTheaterAndCinema                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "theater_and_cinema"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTicketsAndReservations            IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "tickets_and_reservations"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTobaccoSmokeAndVapeShops          IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "tobacco_smoke_and_vape_shops"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTollsAndFees                      IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "tolls_and_fees"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTouristInformationAndServices     IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "tourist_information_and_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTowingAndRoadsideAssistance       IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "towing_and_roadside_assistance"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDToyStores                         IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "toy_stores"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTransportation                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "transportation"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTravel                            IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "travel"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTravelServices                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "travel_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDTravelSoftware                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "travel_software"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDUrologists                        IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "urologists"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDUtilities                         IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "utilities"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDVehicleRentals                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "vehicle_rentals"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDVendingMachine                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "vending_machine"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDVenues                            IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "venues"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDVeterinarians                     IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "veterinarians"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDVideoGames                        IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "video_games"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDVintageAndThrift                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "vintage_and_thrift"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDWarehousesAndWholesaleStores      IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "warehouses_and_wholesale_stores"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDWaterAndWasteManagementServices   IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "water_and_waste_management_services"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDWebInfrastructure                 IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "web_infrastructure"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDWeddingAndBridal                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "wedding_and_bridal"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDWomenSClothing                    IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "women_s_clothing"
	IssuingAuthorizationEnrichedMerchantDataMerchantIndustryIDZoosAndAquariums                  IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID = "zoos_and_aquariums"
)

type IssuingAuthorizationEnrichedMerchantDataThirdPartyDataSource string

// List of values that IssuingAuthorizationEnrichedMerchantDataThirdPartyDataSource can take
const (
	IssuingAuthorizationEnrichedMerchantDataThirdPartyDataSourceSpade IssuingAuthorizationEnrichedMerchantDataThirdPartyDataSource = "spade"
)

// Category of the third party.
type IssuingAuthorizationEnrichedMerchantDataThirdPartyType string

// List of values that IssuingAuthorizationEnrichedMerchantDataThirdPartyType can take
const (
	IssuingAuthorizationEnrichedMerchantDataThirdPartyTypeBuyNowPayLater   IssuingAuthorizationEnrichedMerchantDataThirdPartyType = "buy_now_pay_later"
	IssuingAuthorizationEnrichedMerchantDataThirdPartyTypeDeliveryService  IssuingAuthorizationEnrichedMerchantDataThirdPartyType = "delivery_service"
	IssuingAuthorizationEnrichedMerchantDataThirdPartyTypeMarketplace      IssuingAuthorizationEnrichedMerchantDataThirdPartyType = "marketplace"
	IssuingAuthorizationEnrichedMerchantDataThirdPartyTypeOther            IssuingAuthorizationEnrichedMerchantDataThirdPartyType = "other"
	IssuingAuthorizationEnrichedMerchantDataThirdPartyTypePaymentProcessor IssuingAuthorizationEnrichedMerchantDataThirdPartyType = "payment_processor"
	IssuingAuthorizationEnrichedMerchantDataThirdPartyTypePlatform         IssuingAuthorizationEnrichedMerchantDataThirdPartyType = "platform"
)

// The type of purchase.
type IssuingAuthorizationFleetPurchaseType string

// List of values that IssuingAuthorizationFleetPurchaseType can take
const (
	IssuingAuthorizationFleetPurchaseTypeFuelAndNonFuelPurchase IssuingAuthorizationFleetPurchaseType = "fuel_and_non_fuel_purchase"
	IssuingAuthorizationFleetPurchaseTypeFuelPurchase           IssuingAuthorizationFleetPurchaseType = "fuel_purchase"
	IssuingAuthorizationFleetPurchaseTypeNonFuelPurchase        IssuingAuthorizationFleetPurchaseType = "non_fuel_purchase"
)

// The type of fuel service.
type IssuingAuthorizationFleetServiceType string

// List of values that IssuingAuthorizationFleetServiceType can take
const (
	IssuingAuthorizationFleetServiceTypeFullService        IssuingAuthorizationFleetServiceType = "full_service"
	IssuingAuthorizationFleetServiceTypeNonFuelTransaction IssuingAuthorizationFleetServiceType = "non_fuel_transaction"
	IssuingAuthorizationFleetServiceTypeSelfService        IssuingAuthorizationFleetServiceType = "self_service"
)

// The funding source that this credential can support.
type IssuingAuthorizationFlexibleCredentialSecondaryCredentialFunding string

// List of values that IssuingAuthorizationFlexibleCredentialSecondaryCredentialFunding can take
const (
	IssuingAuthorizationFlexibleCredentialSecondaryCredentialFundingCredit  IssuingAuthorizationFlexibleCredentialSecondaryCredentialFunding = "credit"
	IssuingAuthorizationFlexibleCredentialSecondaryCredentialFundingDebit   IssuingAuthorizationFlexibleCredentialSecondaryCredentialFunding = "debit"
	IssuingAuthorizationFlexibleCredentialSecondaryCredentialFundingPrepaid IssuingAuthorizationFlexibleCredentialSecondaryCredentialFunding = "prepaid"
)

// The method by which the fraud challenge was delivered to the cardholder.
type IssuingAuthorizationFraudChallengeChannel string

// List of values that IssuingAuthorizationFraudChallengeChannel can take
const (
	IssuingAuthorizationFraudChallengeChannelSms IssuingAuthorizationFraudChallengeChannel = "sms"
)

// The status of the fraud challenge.
type IssuingAuthorizationFraudChallengeStatus string

// List of values that IssuingAuthorizationFraudChallengeStatus can take
const (
	IssuingAuthorizationFraudChallengeStatusExpired       IssuingAuthorizationFraudChallengeStatus = "expired"
	IssuingAuthorizationFraudChallengeStatusPending       IssuingAuthorizationFraudChallengeStatus = "pending"
	IssuingAuthorizationFraudChallengeStatusRejected      IssuingAuthorizationFraudChallengeStatus = "rejected"
	IssuingAuthorizationFraudChallengeStatusUndeliverable IssuingAuthorizationFraudChallengeStatus = "undeliverable"
	IssuingAuthorizationFraudChallengeStatusVerified      IssuingAuthorizationFraudChallengeStatus = "verified"
)

// If the challenge is not deliverable, the reason why.
type IssuingAuthorizationFraudChallengeUndeliverableReason string

// List of values that IssuingAuthorizationFraudChallengeUndeliverableReason can take
const (
	IssuingAuthorizationFraudChallengeUndeliverableReasonNoPhoneNumber          IssuingAuthorizationFraudChallengeUndeliverableReason = "no_phone_number"
	IssuingAuthorizationFraudChallengeUndeliverableReasonUnsupportedPhoneNumber IssuingAuthorizationFraudChallengeUndeliverableReason = "unsupported_phone_number"
)

// The type of fuel that was purchased.
type IssuingAuthorizationFuelType string

// List of values that IssuingAuthorizationFuelType can take
const (
	IssuingAuthorizationFuelTypeDiesel          IssuingAuthorizationFuelType = "diesel"
	IssuingAuthorizationFuelTypeOther           IssuingAuthorizationFuelType = "other"
	IssuingAuthorizationFuelTypeUnleadedPlus    IssuingAuthorizationFuelType = "unleaded_plus"
	IssuingAuthorizationFuelTypeUnleadedRegular IssuingAuthorizationFuelType = "unleaded_regular"
	IssuingAuthorizationFuelTypeUnleadedSuper   IssuingAuthorizationFuelType = "unleaded_super"
)

// The units for `quantity_decimal`.
type IssuingAuthorizationFuelUnit string

// List of values that IssuingAuthorizationFuelUnit can take
const (
	IssuingAuthorizationFuelUnitChargingMinute IssuingAuthorizationFuelUnit = "charging_minute"
	IssuingAuthorizationFuelUnitImperialGallon IssuingAuthorizationFuelUnit = "imperial_gallon"
	IssuingAuthorizationFuelUnitKilogram       IssuingAuthorizationFuelUnit = "kilogram"
	IssuingAuthorizationFuelUnitKilowattHour   IssuingAuthorizationFuelUnit = "kilowatt_hour"
	IssuingAuthorizationFuelUnitLiter          IssuingAuthorizationFuelUnit = "liter"
	IssuingAuthorizationFuelUnitOther          IssuingAuthorizationFuelUnit = "other"
	IssuingAuthorizationFuelUnitPound          IssuingAuthorizationFuelUnit = "pound"
	IssuingAuthorizationFuelUnitUSGallon       IssuingAuthorizationFuelUnit = "us_gallon"
)

// The type of fuel that was purchased.
type IssuingAuthorizationFuelsType string

// List of values that IssuingAuthorizationFuelsType can take
const (
	IssuingAuthorizationFuelsTypeDiesel          IssuingAuthorizationFuelsType = "diesel"
	IssuingAuthorizationFuelsTypeOther           IssuingAuthorizationFuelsType = "other"
	IssuingAuthorizationFuelsTypeUnleadedPlus    IssuingAuthorizationFuelsType = "unleaded_plus"
	IssuingAuthorizationFuelsTypeUnleadedRegular IssuingAuthorizationFuelsType = "unleaded_regular"
	IssuingAuthorizationFuelsTypeUnleadedSuper   IssuingAuthorizationFuelsType = "unleaded_super"
)

// The units for `quantity_decimal`.
type IssuingAuthorizationFuelsUnit string

// List of values that IssuingAuthorizationFuelsUnit can take
const (
	IssuingAuthorizationFuelsUnitChargingMinute IssuingAuthorizationFuelsUnit = "charging_minute"
	IssuingAuthorizationFuelsUnitImperialGallon IssuingAuthorizationFuelsUnit = "imperial_gallon"
	IssuingAuthorizationFuelsUnitKilogram       IssuingAuthorizationFuelsUnit = "kilogram"
	IssuingAuthorizationFuelsUnitKilowattHour   IssuingAuthorizationFuelsUnit = "kilowatt_hour"
	IssuingAuthorizationFuelsUnitLiter          IssuingAuthorizationFuelsUnit = "liter"
	IssuingAuthorizationFuelsUnitOther          IssuingAuthorizationFuelsUnit = "other"
	IssuingAuthorizationFuelsUnitPound          IssuingAuthorizationFuelsUnit = "pound"
	IssuingAuthorizationFuelsUnitUSGallon       IssuingAuthorizationFuelsUnit = "us_gallon"
)

// The type of healthcare transaction. `medical` for FSA/HSA-eligible healthcare purchases; `transit_for_healthcare` for FSA/HSA-eligible transit for healthcare purchases.
type IssuingAuthorizationHealthcarePurchaseType string

// List of values that IssuingAuthorizationHealthcarePurchaseType can take
const (
	IssuingAuthorizationHealthcarePurchaseTypeMedical              IssuingAuthorizationHealthcarePurchaseType = "medical"
	IssuingAuthorizationHealthcarePurchaseTypeTransitForHealthcare IssuingAuthorizationHealthcarePurchaseType = "transit_for_healthcare"
)

// IIAS verification status from the merchant terminal. For Visa, this value will always be iias_verified. Defaults to not_verified when the network does not provide IIAS status.
type IssuingAuthorizationHealthcareVerificationStatus string

// List of values that IssuingAuthorizationHealthcareVerificationStatus can take
const (
	IssuingAuthorizationHealthcareVerificationStatusIiasMerchantExempt       IssuingAuthorizationHealthcareVerificationStatus = "iias_merchant_exempt"
	IssuingAuthorizationHealthcareVerificationStatusIiasMerchantNotCertified IssuingAuthorizationHealthcareVerificationStatus = "iias_merchant_not_certified"
	IssuingAuthorizationHealthcareVerificationStatusIiasVerified             IssuingAuthorizationHealthcareVerificationStatus = "iias_verified"
	IssuingAuthorizationHealthcareVerificationStatusNotVerified              IssuingAuthorizationHealthcareVerificationStatus = "not_verified"
)

// The point-of-sale initiation condition. This is null when the card network did not provide one.
type IssuingAuthorizationPosCondition string

// List of values that IssuingAuthorizationPosCondition can take
const (
	IssuingAuthorizationPosConditionAccountVerification IssuingAuthorizationPosCondition = "account_verification"
	IssuingAuthorizationPosConditionCardNotPresent      IssuingAuthorizationPosCondition = "card_not_present"
	IssuingAuthorizationPosConditionCardPresent         IssuingAuthorizationPosCondition = "card_present"
	IssuingAuthorizationPosConditionECommerce           IssuingAuthorizationPosCondition = "e_commerce"
	IssuingAuthorizationPosConditionKeyEnteredPos       IssuingAuthorizationPosCondition = "key_entered_pos"
	IssuingAuthorizationPosConditionOther               IssuingAuthorizationPosCondition = "other"
	IssuingAuthorizationPosConditionPINEntered          IssuingAuthorizationPosCondition = "pin_entered"
	IssuingAuthorizationPosConditionRecurringOrMOTO     IssuingAuthorizationPosCondition = "recurring_or_moto"
)

// Indicates whether this object and its related objects have been redacted or not.
type IssuingAuthorizationRedactionStatus string

// List of values that IssuingAuthorizationRedactionStatus can take
const (
	IssuingAuthorizationRedactionStatusProcessing IssuingAuthorizationRedactionStatus = "processing"
	IssuingAuthorizationRedactionStatusRedacted   IssuingAuthorizationRedactionStatus = "redacted"
	IssuingAuthorizationRedactionStatusValidated  IssuingAuthorizationRedactionStatus = "validated"
)

// When an authorization is approved or declined by you or by Stripe, this field provides additional detail on the reason for the outcome.
type IssuingAuthorizationRequestHistoryReason string

// List of values that IssuingAuthorizationRequestHistoryReason can take
const (
	IssuingAuthorizationRequestHistoryReasonAccountDisabled                IssuingAuthorizationRequestHistoryReason = "account_disabled"
	IssuingAuthorizationRequestHistoryReasonCardActive                     IssuingAuthorizationRequestHistoryReason = "card_active"
	IssuingAuthorizationRequestHistoryReasonCardCanceled                   IssuingAuthorizationRequestHistoryReason = "card_canceled"
	IssuingAuthorizationRequestHistoryReasonCardExpired                    IssuingAuthorizationRequestHistoryReason = "card_expired"
	IssuingAuthorizationRequestHistoryReasonCardInactive                   IssuingAuthorizationRequestHistoryReason = "card_inactive"
	IssuingAuthorizationRequestHistoryReasonCardholderBlocked              IssuingAuthorizationRequestHistoryReason = "cardholder_blocked"
	IssuingAuthorizationRequestHistoryReasonCardholderInactive             IssuingAuthorizationRequestHistoryReason = "cardholder_inactive"
	IssuingAuthorizationRequestHistoryReasonCardholderVerificationRequired IssuingAuthorizationRequestHistoryReason = "cardholder_verification_required"
	IssuingAuthorizationRequestHistoryReasonInsecureAuthorizationMethod    IssuingAuthorizationRequestHistoryReason = "insecure_authorization_method"
	IssuingAuthorizationRequestHistoryReasonInsufficientFunds              IssuingAuthorizationRequestHistoryReason = "insufficient_funds"
	IssuingAuthorizationRequestHistoryReasonNetworkFallback                IssuingAuthorizationRequestHistoryReason = "network_fallback"
	IssuingAuthorizationRequestHistoryReasonNotAllowed                     IssuingAuthorizationRequestHistoryReason = "not_allowed"
	IssuingAuthorizationRequestHistoryReasonPINBlocked                     IssuingAuthorizationRequestHistoryReason = "pin_blocked"
	IssuingAuthorizationRequestHistoryReasonSpendingControls               IssuingAuthorizationRequestHistoryReason = "spending_controls"
	IssuingAuthorizationRequestHistoryReasonStripeInternalError            IssuingAuthorizationRequestHistoryReason = "stripe_internal_error"
	IssuingAuthorizationRequestHistoryReasonSuspectedFraud                 IssuingAuthorizationRequestHistoryReason = "suspected_fraud"
	IssuingAuthorizationRequestHistoryReasonVerificationFailed             IssuingAuthorizationRequestHistoryReason = "verification_failed"
	IssuingAuthorizationRequestHistoryReasonWebhookApproved                IssuingAuthorizationRequestHistoryReason = "webhook_approved"
	IssuingAuthorizationRequestHistoryReasonWebhookDeclined                IssuingAuthorizationRequestHistoryReason = "webhook_declined"
	IssuingAuthorizationRequestHistoryReasonWebhookError                   IssuingAuthorizationRequestHistoryReason = "webhook_error"
	IssuingAuthorizationRequestHistoryReasonWebhookTimeout                 IssuingAuthorizationRequestHistoryReason = "webhook_timeout"
)

// The current status of the authorization in its lifecycle.
type IssuingAuthorizationStatus string

// List of values that IssuingAuthorizationStatus can take
const (
	IssuingAuthorizationStatusClosed   IssuingAuthorizationStatus = "closed"
	IssuingAuthorizationStatusExpired  IssuingAuthorizationStatus = "expired"
	IssuingAuthorizationStatusPending  IssuingAuthorizationStatus = "pending"
	IssuingAuthorizationStatusReversed IssuingAuthorizationStatus = "reversed"
)

// The method used to confirm the cardholder's identity.
type IssuingAuthorizationTerminalDataCardholderVerificationResult string

// List of values that IssuingAuthorizationTerminalDataCardholderVerificationResult can take
const (
	IssuingAuthorizationTerminalDataCardholderVerificationResultFailed          IssuingAuthorizationTerminalDataCardholderVerificationResult = "failed"
	IssuingAuthorizationTerminalDataCardholderVerificationResultNone            IssuingAuthorizationTerminalDataCardholderVerificationResult = "none"
	IssuingAuthorizationTerminalDataCardholderVerificationResultPIN             IssuingAuthorizationTerminalDataCardholderVerificationResult = "pin"
	IssuingAuthorizationTerminalDataCardholderVerificationResultPINAndSignature IssuingAuthorizationTerminalDataCardholderVerificationResult = "pin_and_signature"
	IssuingAuthorizationTerminalDataCardholderVerificationResultSignature       IssuingAuthorizationTerminalDataCardholderVerificationResult = "signature"
	IssuingAuthorizationTerminalDataCardholderVerificationResultUnknown         IssuingAuthorizationTerminalDataCardholderVerificationResult = "unknown"
)

// The ISO 639-1 language code of the device associated with the tokenization request.
type IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage string

// List of values that IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage can take
const (
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageAa IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "aa"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageAb IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ab"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageAe IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ae"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageAf IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "af"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageAk IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ak"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageAm IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "am"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageAn IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "an"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageAR IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ar"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageAs IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "as"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageAv IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "av"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageAy IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ay"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageAz IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "az"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageBa IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ba"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageBe IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "be"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageBG IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "bg"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageBi IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "bi"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageBm IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "bm"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageBn IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "bn"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageBo IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "bo"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageBr IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "br"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageBs IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "bs"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageCa IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ca"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageCe IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ce"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageCh IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ch"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageCo IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "co"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageCr IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "cr"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageCS IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "cs"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageCu IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "cu"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageCv IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "cv"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageCy IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "cy"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageDA IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "da"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageDE IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "de"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageDv IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "dv"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageDz IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "dz"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageEe IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ee"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageEL IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "el"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageEN IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "en"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageEo IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "eo"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageES IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "es"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageET IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "et"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageEU IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "eu"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageFa IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "fa"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageFf IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ff"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageFI IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "fi"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageFj IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "fj"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageFo IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "fo"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageFR IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "fr"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageFy IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "fy"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageGa IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ga"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageGd IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "gd"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageGl IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "gl"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageGn IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "gn"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageGu IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "gu"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageGv IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "gv"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageHa IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ha"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageHE IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "he"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageHi IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "hi"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageHo IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ho"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageHR IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "hr"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageHt IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ht"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageHU IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "hu"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageHy IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "hy"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageHz IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "hz"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageIa IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ia"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageID IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "id"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageIe IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ie"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageIg IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ig"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageIi IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ii"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageIk IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ik"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageIo IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "io"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageIs IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "is"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageIT IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "it"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageIu IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "iu"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageJA IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ja"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageJv IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "jv"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageKa IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ka"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageKg IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "kg"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageKi IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ki"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageKj IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "kj"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageKk IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "kk"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageKl IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "kl"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageKm IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "km"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageKn IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "kn"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageKO IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ko"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageKr IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "kr"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageKs IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ks"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageKu IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ku"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageKv IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "kv"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageKw IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "kw"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageKy IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ky"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageLa IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "la"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageLb IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "lb"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageLg IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "lg"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageLi IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "li"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageLn IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ln"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageLo IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "lo"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageLT IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "lt"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageLu IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "lu"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageLV IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "lv"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageMg IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "mg"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageMh IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "mh"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageMi IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "mi"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageMk IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "mk"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageMl IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ml"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageMn IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "mn"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageMr IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "mr"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageMS IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ms"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageMT IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "mt"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageMy IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "my"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageNa IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "na"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageNB IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "nb"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageNd IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "nd"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageNe IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ne"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageNg IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ng"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageNL IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "nl"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageNn IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "nn"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageNo IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "no"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageNr IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "nr"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageNv IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "nv"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageNy IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ny"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageOc IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "oc"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageOj IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "oj"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageOm IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "om"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageOr IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "or"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageOs IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "os"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguagePa IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "pa"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguagePi IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "pi"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguagePL IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "pl"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguagePs IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ps"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguagePT IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "pt"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageQu IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "qu"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageRm IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "rm"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageRn IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "rn"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageRO IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ro"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageRU IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ru"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageRw IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "rw"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageSa IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "sa"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageSc IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "sc"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageSd IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "sd"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageSe IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "se"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageSg IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "sg"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageSi IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "si"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageSK IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "sk"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageSL IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "sl"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageSm IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "sm"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageSn IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "sn"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageSo IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "so"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageSq IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "sq"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageSr IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "sr"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageSs IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ss"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageSt IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "st"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageSu IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "su"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageSV IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "sv"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageSw IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "sw"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageTa IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ta"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageTe IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "te"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageTg IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "tg"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageTH IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "th"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageTi IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ti"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageTk IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "tk"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageTl IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "tl"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageTn IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "tn"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageTo IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "to"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageTR IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "tr"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageTS IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ts"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageTt IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "tt"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageTw IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "tw"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageTy IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ty"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageUg IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ug"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageUk IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "uk"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageUr IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ur"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageUz IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "uz"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageVe IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "ve"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageVI IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "vi"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageVo IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "vo"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageWa IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "wa"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageWo IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "wo"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageXh IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "xh"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageYi IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "yi"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageYo IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "yo"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageZa IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "za"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageZH IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "zh"
	IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguageZu IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage = "zu"
)

// The card network for this token.
type IssuingAuthorizationTokenDetailsNetworkDataType string

// List of values that IssuingAuthorizationTokenDetailsNetworkDataType can take
const (
	IssuingAuthorizationTokenDetailsNetworkDataTypeMastercard IssuingAuthorizationTokenDetailsNetworkDataType = "mastercard"
	IssuingAuthorizationTokenDetailsNetworkDataTypeVisa       IssuingAuthorizationTokenDetailsNetworkDataType = "visa"
)

// The network's recommendation to Stripe for this token activation request.
type IssuingAuthorizationTokenDetailsNetworkDataVisaTokenDecisionRecommendation string

// List of values that IssuingAuthorizationTokenDetailsNetworkDataVisaTokenDecisionRecommendation can take
const (
	IssuingAuthorizationTokenDetailsNetworkDataVisaTokenDecisionRecommendationApprove         IssuingAuthorizationTokenDetailsNetworkDataVisaTokenDecisionRecommendation = "approve"
	IssuingAuthorizationTokenDetailsNetworkDataVisaTokenDecisionRecommendationDecline         IssuingAuthorizationTokenDetailsNetworkDataVisaTokenDecisionRecommendation = "decline"
	IssuingAuthorizationTokenDetailsNetworkDataVisaTokenDecisionRecommendationRecommendIDAndV IssuingAuthorizationTokenDetailsNetworkDataVisaTokenDecisionRecommendation = "recommend_id_and_v"
)

// The method used for tokenizing a card.
type IssuingAuthorizationTokenDetailsNetworkDataWalletProviderCardNumberSource string

// List of values that IssuingAuthorizationTokenDetailsNetworkDataWalletProviderCardNumberSource can take
const (
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderCardNumberSourceApp    IssuingAuthorizationTokenDetailsNetworkDataWalletProviderCardNumberSource = "app"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderCardNumberSourceManual IssuingAuthorizationTokenDetailsNetworkDataWalletProviderCardNumberSource = "manual"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderCardNumberSourceOnFile IssuingAuthorizationTokenDetailsNetworkDataWalletProviderCardNumberSource = "on_file"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderCardNumberSourceOther  IssuingAuthorizationTokenDetailsNetworkDataWalletProviderCardNumberSource = "other"
)

// The reasons for suggested tokenization given by the card network.
type IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode string

// List of values that IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode can take
const (
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeAccountCardTooNew                       IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "account_card_too_new"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeAccountRecentlyChanged                  IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "account_recently_changed"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeAccountTooNew                           IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "account_too_new"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeAccountTooNewSinceLaunch                IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "account_too_new_since_launch"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeAdditionalDevice                        IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "additional_device"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeDataExpired                             IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "data_expired"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeDeferIDVDecision                        IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "defer_id_v_decision"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeDeviceRecentlyLost                      IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "device_recently_lost"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeGoodActivityHistory                     IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "good_activity_history"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeHasSuspendedTokens                      IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "has_suspended_tokens"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeHighRisk                                IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "high_risk"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeInactiveAccount                         IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "inactive_account"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeLongAccountTenure                       IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "long_account_tenure"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeLowAccountScore                         IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "low_account_score"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeLowDeviceScore                          IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "low_device_score"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeLowPhoneNumberScore                     IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "low_phone_number_score"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeNetworkServiceError                     IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "network_service_error"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeOutsideHomeTerritory                    IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "outside_home_territory"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeProvisioningCardholderMismatch          IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "provisioning_cardholder_mismatch"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeProvisioningDeviceAndCardholderMismatch IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "provisioning_device_and_cardholder_mismatch"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeProvisioningDeviceMismatch              IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "provisioning_device_mismatch"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeSameDeviceNoPriorAuthentication         IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "same_device_no_prior_authentication"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeSameDeviceSuccessfulPriorAuthentication IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "same_device_successful_prior_authentication"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeSoftwareUpdate                          IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "software_update"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeSuspiciousActivity                      IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "suspicious_activity"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeTooManyDifferentCardholders             IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "too_many_different_cardholders"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeTooManyRecentAttempts                   IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "too_many_recent_attempts"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCodeTooManyRecentTokens                     IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode = "too_many_recent_tokens"
)

// The recommendation on responding to the tokenization request.
type IssuingAuthorizationTokenDetailsNetworkDataWalletProviderSuggestedDecision string

// List of values that IssuingAuthorizationTokenDetailsNetworkDataWalletProviderSuggestedDecision can take
const (
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderSuggestedDecisionApprove     IssuingAuthorizationTokenDetailsNetworkDataWalletProviderSuggestedDecision = "approve"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderSuggestedDecisionDecline     IssuingAuthorizationTokenDetailsNetworkDataWalletProviderSuggestedDecision = "decline"
	IssuingAuthorizationTokenDetailsNetworkDataWalletProviderSuggestedDecisionRequireAuth IssuingAuthorizationTokenDetailsNetworkDataWalletProviderSuggestedDecision = "require_auth"
)

// The decision made during token provisioning.
type IssuingAuthorizationTokenDetailsProvisioningDecision string

// List of values that IssuingAuthorizationTokenDetailsProvisioningDecision can take
const (
	IssuingAuthorizationTokenDetailsProvisioningDecisionApprove              IssuingAuthorizationTokenDetailsProvisioningDecision = "approve"
	IssuingAuthorizationTokenDetailsProvisioningDecisionApprovePendingIDAndV IssuingAuthorizationTokenDetailsProvisioningDecision = "approve_pending_id_and_v"
	IssuingAuthorizationTokenDetailsProvisioningDecisionDecline              IssuingAuthorizationTokenDetailsProvisioningDecision = "decline"
)

// The type of the token, indicating how it is used.
type IssuingAuthorizationTokenDetailsTokenType string

// List of values that IssuingAuthorizationTokenDetailsTokenType can take
const (
	IssuingAuthorizationTokenDetailsTokenTypeCardOnFile               IssuingAuthorizationTokenDetailsTokenType = "card_on_file"
	IssuingAuthorizationTokenDetailsTokenTypeCloudBased               IssuingAuthorizationTokenDetailsTokenType = "cloud_based"
	IssuingAuthorizationTokenDetailsTokenTypeCommercePlatform         IssuingAuthorizationTokenDetailsTokenType = "commerce_platform"
	IssuingAuthorizationTokenDetailsTokenTypeCommercialVirtualAccount IssuingAuthorizationTokenDetailsTokenType = "commercial_virtual_account"
	IssuingAuthorizationTokenDetailsTokenTypeSecureElement            IssuingAuthorizationTokenDetailsTokenType = "secure_element"
	IssuingAuthorizationTokenDetailsTokenTypeStaticCredential         IssuingAuthorizationTokenDetailsTokenType = "static_credential"
)

// The type of the authorization, whether it is for a payment or another type.
type IssuingAuthorizationType string

// List of values that IssuingAuthorizationType can take
const (
	IssuingAuthorizationTypeBalanceInquiry            IssuingAuthorizationType = "balance_inquiry"
	IssuingAuthorizationTypePayment                   IssuingAuthorizationType = "payment"
	IssuingAuthorizationTypeProductEligibilityInquiry IssuingAuthorizationType = "product_eligibility_inquiry"
)

// Whether the cardholder provided an address first line and if it matched the cardholder's `billing.address.line1`.
type IssuingAuthorizationVerificationDataCheck string

// List of values that IssuingAuthorizationVerificationDataCheck can take
const (
	IssuingAuthorizationVerificationDataCheckMatch       IssuingAuthorizationVerificationDataCheck = "match"
	IssuingAuthorizationVerificationDataCheckMismatch    IssuingAuthorizationVerificationDataCheck = "mismatch"
	IssuingAuthorizationVerificationDataCheckNotProvided IssuingAuthorizationVerificationDataCheck = "not_provided"
)

// The entity that requested the exemption, either the acquiring merchant or the Issuing user.
type IssuingAuthorizationVerificationDataAuthenticationExemptionClaimedBy string

// List of values that IssuingAuthorizationVerificationDataAuthenticationExemptionClaimedBy can take
const (
	IssuingAuthorizationVerificationDataAuthenticationExemptionClaimedByAcquirer IssuingAuthorizationVerificationDataAuthenticationExemptionClaimedBy = "acquirer"
	IssuingAuthorizationVerificationDataAuthenticationExemptionClaimedByIssuer   IssuingAuthorizationVerificationDataAuthenticationExemptionClaimedBy = "issuer"
)

// The specific exemption claimed for this authorization.
type IssuingAuthorizationVerificationDataAuthenticationExemptionType string

// List of values that IssuingAuthorizationVerificationDataAuthenticationExemptionType can take
const (
	IssuingAuthorizationVerificationDataAuthenticationExemptionTypeLowValueTransaction     IssuingAuthorizationVerificationDataAuthenticationExemptionType = "low_value_transaction"
	IssuingAuthorizationVerificationDataAuthenticationExemptionTypeTransactionRiskAnalysis IssuingAuthorizationVerificationDataAuthenticationExemptionType = "transaction_risk_analysis"
	IssuingAuthorizationVerificationDataAuthenticationExemptionTypeUnknown                 IssuingAuthorizationVerificationDataAuthenticationExemptionType = "unknown"
)

// The outcome of the 3D Secure authentication request.
type IssuingAuthorizationVerificationDataThreeDSecureResult string

// List of values that IssuingAuthorizationVerificationDataThreeDSecureResult can take
const (
	IssuingAuthorizationVerificationDataThreeDSecureResultAttemptAcknowledged IssuingAuthorizationVerificationDataThreeDSecureResult = "attempt_acknowledged"
	IssuingAuthorizationVerificationDataThreeDSecureResultAuthenticated       IssuingAuthorizationVerificationDataThreeDSecureResult = "authenticated"
	IssuingAuthorizationVerificationDataThreeDSecureResultFailed              IssuingAuthorizationVerificationDataThreeDSecureResult = "failed"
	IssuingAuthorizationVerificationDataThreeDSecureResultRequired            IssuingAuthorizationVerificationDataThreeDSecureResult = "required"
)

// The digital wallet used for this transaction. One of `apple_pay`, `google_pay`, or `samsung_pay`. Will populate as `null` when no digital wallet was utilized.
type IssuingAuthorizationWallet string

// List of values that IssuingAuthorizationWallet can take
const (
	IssuingAuthorizationWalletApplePay   IssuingAuthorizationWallet = "apple_pay"
	IssuingAuthorizationWalletGooglePay  IssuingAuthorizationWallet = "google_pay"
	IssuingAuthorizationWalletSamsungPay IssuingAuthorizationWallet = "samsung_pay"
)

// Returns a list of Issuing Authorization objects. The objects are sorted in descending order by creation date, with the most recently created object appearing first.
type IssuingAuthorizationListParams struct {
	ListParams `form:"*"`
	// Only return authorizations that belong to the given card.
	Card *string `form:"card" json:"card,omitempty"`
	// Only return authorizations that belong to the given cardholder.
	Cardholder *string `form:"cardholder" json:"cardholder,omitempty"`
	// Only return authorizations that were created during the given date interval.
	Created *int64 `form:"created" json:"created,omitempty"`
	// Only return authorizations that were created during the given date interval.
	CreatedRange *RangeQueryParams `form:"created" json:"-"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Only return authorizations with the given status. One of `pending`, `closed`, or `reversed`.
	Status *string `form:"status" json:"status,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *IssuingAuthorizationListParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Retrieves an Issuing Authorization object.
type IssuingAuthorizationParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata    map[string]string                      `form:"metadata" json:"metadata,omitempty"`
	UnsetFields []IssuingAuthorizationParamsUnsetField `form:"-" json:"-"`
}

// IssuingAuthorizationParamsUnsetField is the list of fields that can be cleared/unset on IssuingAuthorizationParams.
type IssuingAuthorizationParamsUnsetField string

const (
	IssuingAuthorizationParamsUnsetFieldMetadata IssuingAuthorizationParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *IssuingAuthorizationParams) AddUnsetField(field IssuingAuthorizationParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *IssuingAuthorizationParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *IssuingAuthorizationParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// [Deprecated] Approves a pending Issuing Authorization object. This request should be made within the timeout window of the [real-time authorization](https://docs.stripe.com/docs/issuing/controls/real-time-authorizations) flow.
// This method is deprecated. Instead, [respond directly to the webhook request to approve an authorization](https://docs.stripe.com/docs/issuing/controls/real-time-authorizations#authorization-handling).
type IssuingAuthorizationApproveParams struct {
	Params `form:"*"`
	// If the authorization's `pending_request.is_amount_controllable` property is `true`, you may provide this value to approve a lower amount than `pending_request.amount`. Must be positive (use [`decline`](https://docs.stripe.com/api/issuing/authorizations/decline) to decline an authorization request). If you provide a higher amount, Stripe approves the requested amount, except for [fuel dispenser status checks](https://docs.stripe.com/issuing/purchases/authorizations#fuel-dispenser-authorizations).
	Amount *int64 `form:"amount" json:"amount,omitempty"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata    map[string]string                             `form:"metadata" json:"metadata,omitempty"`
	UnsetFields []IssuingAuthorizationApproveParamsUnsetField `form:"-" json:"-"`
}

// IssuingAuthorizationApproveParamsUnsetField is the list of fields that can be cleared/unset on IssuingAuthorizationApproveParams.
type IssuingAuthorizationApproveParamsUnsetField string

const (
	IssuingAuthorizationApproveParamsUnsetFieldMetadata IssuingAuthorizationApproveParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *IssuingAuthorizationApproveParams) AddUnsetField(field IssuingAuthorizationApproveParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *IssuingAuthorizationApproveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *IssuingAuthorizationApproveParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// [Deprecated] Declines a pending Issuing Authorization object. This request should be made within the timeout window of the [real time authorization](https://docs.stripe.com/docs/issuing/controls/real-time-authorizations) flow.
// This method is deprecated. Instead, [respond directly to the webhook request to decline an authorization](https://docs.stripe.com/docs/issuing/controls/real-time-authorizations#authorization-handling).
type IssuingAuthorizationDeclineParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata    map[string]string                             `form:"metadata" json:"metadata,omitempty"`
	UnsetFields []IssuingAuthorizationDeclineParamsUnsetField `form:"-" json:"-"`
}

// IssuingAuthorizationDeclineParamsUnsetField is the list of fields that can be cleared/unset on IssuingAuthorizationDeclineParams.
type IssuingAuthorizationDeclineParamsUnsetField string

const (
	IssuingAuthorizationDeclineParamsUnsetFieldMetadata IssuingAuthorizationDeclineParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *IssuingAuthorizationDeclineParams) AddUnsetField(field IssuingAuthorizationDeclineParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *IssuingAuthorizationDeclineParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *IssuingAuthorizationDeclineParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Retrieves an Issuing Authorization object.
type IssuingAuthorizationRetrieveParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
}

// AddExpand appends a new field to expand.
func (p *IssuingAuthorizationRetrieveParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// Updates the specified Issuing Authorization object by setting the values of the parameters passed. Any parameters not provided will be left unchanged.
type IssuingAuthorizationUpdateParams struct {
	Params `form:"*"`
	// Specifies which fields in the response should be expanded.
	Expand []*string `form:"expand" json:"expand,omitempty"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format. Individual keys can be unset by posting an empty value to them. All keys can be unset by posting an empty value to `metadata`.
	Metadata    map[string]string                            `form:"metadata" json:"metadata,omitempty"`
	UnsetFields []IssuingAuthorizationUpdateParamsUnsetField `form:"-" json:"-"`
}

// IssuingAuthorizationUpdateParamsUnsetField is the list of fields that can be cleared/unset on IssuingAuthorizationUpdateParams.
type IssuingAuthorizationUpdateParamsUnsetField string

const (
	IssuingAuthorizationUpdateParamsUnsetFieldMetadata IssuingAuthorizationUpdateParamsUnsetField = "metadata"
)

// AddUnsetField adds a field to the list of fields to clear/unset on this params object.
func (p *IssuingAuthorizationUpdateParams) AddUnsetField(field IssuingAuthorizationUpdateParamsUnsetField) {
	p.UnsetFields = append(p.UnsetFields, field)
}

// AddExpand appends a new field to expand.
func (p *IssuingAuthorizationUpdateParams) AddExpand(f string) {
	p.Expand = append(p.Expand, &f)
}

// AddMetadata adds a new key-value pair to the Metadata.
func (p *IssuingAuthorizationUpdateParams) AddMetadata(key string, value string) {
	if p.Metadata == nil {
		p.Metadata = make(map[string]string)
	}

	p.Metadata[key] = value
}

// Detailed breakdown of amount components. These amounts are denominated in `currency` and in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
type IssuingAuthorizationAmountDetails struct {
	// The fee charged by the ATM for the cash withdrawal.
	ATMFee int64 `json:"atm_fee"`
	// The amount of cash requested by the cardholder.
	CashbackAmount int64 `json:"cashback_amount"`
}

// Details about ATM activity, such as the ATM name and location. Present only for ATM transactions (MCC 6011) on supported networks; null otherwise.
type IssuingAuthorizationAtmData struct {
	// The ATM location as provided by the card network, such as a street address or branch descriptor. Not a validated postal address.
	LocationDescriptor string `json:"location_descriptor,omitempty"`
	// The ATM institution or operator name, label, or identifier as provided by the card network. Not guaranteed to be human-readable.
	NameDescriptor string `json:"name_descriptor,omitempty"`
}
type IssuingAuthorizationBalanceResponse struct {
	// The cardholder account type affected by this authorization.
	AccountType IssuingAuthorizationBalanceResponseAccountType `json:"account_type"`
	// The available balance or credit limit in the cardholder's account after the authorization, in the smallest currency unit.
	AvailableBalance int64 `json:"available_balance"`
	// The currency of the remaining balances in the cardholder's account after the authorization.
	Currency Currency `json:"currency"`
	// The current ledger balance or remaining credit amount in the cardholder's account after the authorization, in the smallest currency unit.
	CurrentBalance int64 `json:"current_balance"`
}

// Fees associated with the transaction.
type IssuingAuthorizationCryptoTransactionCryptoTransactionConfirmedFee struct {
	// The fee amount.
	Amount string `json:"amount"`
	// The fee currency.
	Currency Currency `json:"currency"`
	// The fee type.
	Type string `json:"type"`
}

// The confirmed crypto transaction details when `type` is `crypto_transaction_confirmed`; otherwise null.
type IssuingAuthorizationCryptoTransactionCryptoTransactionConfirmed struct {
	// The crypto amount for the confirmed transaction.
	Amount string `json:"amount"`
	// The upcharged MCC amount, if one was applied.
	AmountMCCUpcharged string `json:"amount_mcc_upcharged"`
	// The blockchain network for the confirmed transaction.
	Chain string `json:"chain"`
	// When the transaction was confirmed onchain.
	ConfirmedAt int64 `json:"confirmed_at"`
	// The currency of the crypto transaction amount.
	Currency Currency `json:"currency"`
	// Fees associated with the transaction.
	Fees []*IssuingAuthorizationCryptoTransactionCryptoTransactionConfirmedFee `json:"fees"`
	// The source wallet address for the transaction.
	FromAddress string `json:"from_address"`
	// Memo metadata attached to the transaction, if present.
	Memo string `json:"memo"`
	// The destination wallet address for the transaction.
	ToAddress string `json:"to_address"`
	// The blockchain transaction hash.
	TransactionHash string `json:"transaction_hash"`
}

// Fees associated with the transaction.
type IssuingAuthorizationCryptoTransactionCryptoTransactionFailedFee struct {
	// The fee amount.
	Amount string `json:"amount"`
	// The fee currency.
	Currency Currency `json:"currency"`
	// The fee type.
	Type string `json:"type"`
}

// The failed crypto transaction details when `type` is `crypto_transaction_failed`; otherwise null.
type IssuingAuthorizationCryptoTransactionCryptoTransactionFailed struct {
	// The crypto amount for the failed transaction.
	Amount string `json:"amount"`
	// The upcharged MCC amount, if one was applied.
	AmountMCCUpcharged string `json:"amount_mcc_upcharged"`
	// The blockchain network for the failed transaction.
	Chain string `json:"chain"`
	// The currency of the crypto transaction amount.
	Currency Currency `json:"currency"`
	// When the transaction failed.
	FailedAt int64 `json:"failed_at"`
	// The reason the transaction failed.
	FailureReason string `json:"failure_reason"`
	// Fees associated with the transaction.
	Fees []*IssuingAuthorizationCryptoTransactionCryptoTransactionFailedFee `json:"fees"`
	// The source wallet address for the attempted transaction.
	FromAddress string `json:"from_address"`
	// Memo metadata attached to the transaction, if present.
	Memo string `json:"memo"`
	// The destination wallet address for the attempted transaction when one exists.
	ToAddress string `json:"to_address"`
	// The blockchain transaction hash when one exists.
	TransactionHash string `json:"transaction_hash"`
}

// Array of onchain crypto transactions linked to this resource.
type IssuingAuthorizationCryptoTransaction struct {
	// The confirmed crypto transaction details when `type` is `crypto_transaction_confirmed`; otherwise null.
	CryptoTransactionConfirmed *IssuingAuthorizationCryptoTransactionCryptoTransactionConfirmed `json:"crypto_transaction_confirmed"`
	// The failed crypto transaction details when `type` is `crypto_transaction_failed`; otherwise null.
	CryptoTransactionFailed *IssuingAuthorizationCryptoTransactionCryptoTransactionFailed `json:"crypto_transaction_failed"`
	// The crypto transaction variant for this array entry.
	Type string `json:"type"`
}
type IssuingAuthorizationEnrichedMerchantDataMerchantIndustry struct {
	// Most specific value of the seller's category.
	ID IssuingAuthorizationEnrichedMerchantDataMerchantIndustryID `json:"id"`
	// Increasingly specific textual representations of the seller's category.
	Names []string `json:"names"`
}

// Coordinates of the seller.
type IssuingAuthorizationEnrichedMerchantDataMerchantLocationCoordinates struct {
	// Latitude of the seller's location.
	Latitude float64 `json:"latitude"`
	// Longitude of the seller's location.
	Longitude float64 `json:"longitude"`
}

// Location data of the seller.
type IssuingAuthorizationEnrichedMerchantDataMerchantLocation struct {
	// Address details of the seller.
	Address *Address `json:"address"`
	// Coordinates of the seller.
	Coordinates *IssuingAuthorizationEnrichedMerchantDataMerchantLocationCoordinates `json:"coordinates"`
}

// If `spade` is a data source, this hash contains details provided by Spade.
type IssuingAuthorizationEnrichedMerchantDataMerchantSpade struct {
	// Unified identifier for the seller.
	CounterpartyID string `json:"counterparty_id"`
	// Unified identifier for the seller's location.
	LocationID string `json:"location_id"`
}

// Additional details about the seller (grocery store, e-commerce website, and so on) where the card authorization happened.
type IssuingAuthorizationEnrichedMerchantDataMerchant struct {
	DataSources []IssuingAuthorizationEnrichedMerchantDataMerchantDataSource `json:"data_sources"`
	Industry    *IssuingAuthorizationEnrichedMerchantDataMerchantIndustry    `json:"industry"`
	// Location data of the seller.
	Location *IssuingAuthorizationEnrichedMerchantDataMerchantLocation `json:"location"`
	// Image link to the seller's logo.
	Logo string `json:"logo"`
	// The name of the seller.
	Name string `json:"name"`
	// Phone number of the seller.
	Phone string `json:"phone"`
	// If `spade` is a data source, this hash contains details provided by Spade.
	Spade *IssuingAuthorizationEnrichedMerchantDataMerchantSpade `json:"spade"`
	// URL of the seller's website.
	URL string `json:"url"`
}

// If `spade` is a data source, this hash contains details provided by Spade.
type IssuingAuthorizationEnrichedMerchantDataThirdPartySpade struct {
	// Unified identifier for the third party.
	ThirdPartyID string `json:"third_party_id"`
}

// An array of third parties involved in the card authorization, when applicable.
type IssuingAuthorizationEnrichedMerchantDataThirdParty struct {
	DataSources []IssuingAuthorizationEnrichedMerchantDataThirdPartyDataSource `json:"data_sources"`
	// Image link to the third party's logo.
	Logo string `json:"logo"`
	// Name of the third party.
	Name string `json:"name"`
	// If `spade` is a data source, this hash contains details provided by Spade.
	Spade *IssuingAuthorizationEnrichedMerchantDataThirdPartySpade `json:"spade"`
	// Category of the third party.
	Type IssuingAuthorizationEnrichedMerchantDataThirdPartyType `json:"type"`
}

// Enriched merchant data for this authorization.
type IssuingAuthorizationEnrichedMerchantData struct {
	// Additional details about the seller (grocery store, e-commerce website, and so on) where the card authorization happened.
	Merchant *IssuingAuthorizationEnrichedMerchantDataMerchant `json:"merchant"`
	// An array of third parties involved in the card authorization, when applicable.
	ThirdParties []*IssuingAuthorizationEnrichedMerchantDataThirdParty `json:"third_parties"`
}

// Answers to prompts presented to the cardholder at the point of sale. Prompted fields vary depending on the configuration of your physical fleet cards. Typical points of sale support only numeric entry.
type IssuingAuthorizationFleetCardholderPromptData struct {
	// [Deprecated] An alphanumeric ID, though typical point of sales only support numeric entry. The card program can be configured to prompt for a vehicle ID, driver ID, or generic ID.
	// Deprecated:
	AlphanumericID string `json:"alphanumeric_id"`
	// Driver ID.
	DriverID string `json:"driver_id"`
	// Odometer reading.
	Odometer int64 `json:"odometer"`
	// An alphanumeric ID. This field is used when a vehicle ID, driver ID, or generic ID is entered by the cardholder, but the merchant or card network did not specify the prompt type.
	UnspecifiedID string `json:"unspecified_id"`
	// User ID.
	UserID string `json:"user_id"`
	// Vehicle number.
	VehicleNumber string `json:"vehicle_number"`
}

// Breakdown of fuel portion of the purchase.
type IssuingAuthorizationFleetReportedBreakdownFuel struct {
	// Gross fuel amount that should equal Fuel Quantity multiplied by Fuel Unit Cost, inclusive of taxes.
	GrossAmountDecimal decimal.Decimal `json:"gross_amount_decimal"`
}

// Breakdown of non-fuel portion of the purchase.
type IssuingAuthorizationFleetReportedBreakdownNonFuel struct {
	// Gross non-fuel amount that should equal the sum of the line items, inclusive of taxes.
	GrossAmountDecimal decimal.Decimal `json:"gross_amount_decimal"`
}

// Information about tax included in this transaction.
type IssuingAuthorizationFleetReportedBreakdownTax struct {
	// Amount of state or provincial Sales Tax included in the transaction amount. `null` if not reported by merchant or not subject to tax.
	LocalAmountDecimal decimal.Decimal `json:"local_amount_decimal"`
	// Amount of national Sales Tax or VAT included in the transaction amount. `null` if not reported by merchant or not subject to tax.
	NationalAmountDecimal decimal.Decimal `json:"national_amount_decimal"`
}

// More information about the total amount. Typically this information is received from the merchant after the authorization has been approved and the fuel dispensed. This information is not guaranteed to be accurate as some merchants may provide unreliable data.
type IssuingAuthorizationFleetReportedBreakdown struct {
	// Breakdown of fuel portion of the purchase.
	Fuel *IssuingAuthorizationFleetReportedBreakdownFuel `json:"fuel"`
	// Breakdown of non-fuel portion of the purchase.
	NonFuel *IssuingAuthorizationFleetReportedBreakdownNonFuel `json:"non_fuel"`
	// Information about tax included in this transaction.
	Tax *IssuingAuthorizationFleetReportedBreakdownTax `json:"tax"`
}

// Fleet-specific information for authorizations using Fleet cards.
type IssuingAuthorizationFleet struct {
	// Answers to prompts presented to the cardholder at the point of sale. Prompted fields vary depending on the configuration of your physical fleet cards. Typical points of sale support only numeric entry.
	CardholderPromptData *IssuingAuthorizationFleetCardholderPromptData `json:"cardholder_prompt_data"`
	// The type of purchase.
	PurchaseType IssuingAuthorizationFleetPurchaseType `json:"purchase_type"`
	// More information about the total amount. Typically this information is received from the merchant after the authorization has been approved and the fuel dispensed. This information is not guaranteed to be accurate as some merchants may provide unreliable data.
	ReportedBreakdown *IssuingAuthorizationFleetReportedBreakdown `json:"reported_breakdown"`
	// The type of fuel service.
	ServiceType IssuingAuthorizationFleetServiceType `json:"service_type"`
}

// Details about the eligible secondary credentials for this authorization.
type IssuingAuthorizationFlexibleCredentialSecondaryCredential struct {
	// The funding source that this credential can support.
	Funding IssuingAuthorizationFlexibleCredentialSecondaryCredentialFunding `json:"funding,omitempty"`
	// Unique reference of this credential within this array.
	Key string `json:"key,omitempty"`
}

// Details about the flexible credential options for this authorization. This is only populated when enrolled to flex credentials
type IssuingAuthorizationFlexibleCredential struct {
	// The authorization identifier of a prior product eligibility inquiry that selected the credential for this authorization, if exists.
	ProductEligibilityInquiry string `json:"product_eligibility_inquiry,omitempty"`
	// Details about the eligible secondary credentials for this authorization.
	SecondaryCredentials []*IssuingAuthorizationFlexibleCredentialSecondaryCredential `json:"secondary_credentials,omitempty"`
	// The `key` of the selected secondary credential for this authorization. Null if the card's primary credential was selected.
	SelectedSecondary string `json:"selected_secondary,omitempty"`
}

// Fraud challenges sent to the cardholder, if this authorization was declined for fraud risk reasons.
type IssuingAuthorizationFraudChallenge struct {
	// The method by which the fraud challenge was delivered to the cardholder.
	Channel IssuingAuthorizationFraudChallengeChannel `json:"channel"`
	// The status of the fraud challenge.
	Status IssuingAuthorizationFraudChallengeStatus `json:"status"`
	// If the challenge is not deliverable, the reason why.
	UndeliverableReason IssuingAuthorizationFraudChallengeUndeliverableReason `json:"undeliverable_reason"`
}

// Information about fuel that was purchased with this transaction. Typically this information is received from the merchant after the authorization has been approved and the fuel dispensed.
type IssuingAuthorizationFuel struct {
	// [Conexxus Payment System Product Code](https://www.conexxus.org/conexxus-payment-system-product-codes) identifying the primary fuel product purchased.
	IndustryProductCode string `json:"industry_product_code"`
	// The quantity of `unit`s of fuel that was dispensed, represented as a decimal string with at most 12 decimal places.
	QuantityDecimal decimal.Decimal `json:"quantity_decimal"`
	// The type of fuel that was purchased.
	Type IssuingAuthorizationFuelType `json:"type"`
	// The units for `quantity_decimal`.
	Unit IssuingAuthorizationFuelUnit `json:"unit"`
	// The cost in cents per each unit of fuel, represented as a decimal string with at most 12 decimal places.
	UnitCostDecimal decimal.Decimal `json:"unit_cost_decimal"`
}

// Information about the list of fuel items that were purchased with this transaction. Typically this information is received from the merchant after the authorization has been approved and the fuel dispensed.
type IssuingAuthorizationFuels struct {
	// [Conexxus Payment System Product Code](https://www.conexxus.org/conexxus-payment-system-product-codes) identifying the primary fuel product purchased.
	IndustryProductCode string `json:"industry_product_code"`
	// The quantity of `unit`s of fuel that was dispensed, represented as a decimal string with at most 12 decimal places.
	QuantityDecimal decimal.Decimal `json:"quantity_decimal"`
	// The type of fuel that was purchased.
	Type IssuingAuthorizationFuelsType `json:"type"`
	// The units for `quantity_decimal`.
	Unit IssuingAuthorizationFuelsUnit `json:"unit"`
	// The cost in cents per each unit of fuel, represented as a decimal string with at most 12 decimal places.
	UnitCostDecimal decimal.Decimal `json:"unit_cost_decimal"`
}

// Details about the IIAS FSA/HSA healthcare amounts on this authorization.
type IssuingAuthorizationHealthcare struct {
	// Clinic and urgent care sub-amount for Visa only. Null if the merchant did not include this amount.
	ClinicAmount int64 `json:"clinic_amount,omitempty"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency,omitempty"`
	// Dental care sub-amount for Visa only. Null if the merchant did not include this amount.
	DentalAmount int64 `json:"dental_amount,omitempty"`
	// Prescription drug sub-amount. Null if the merchant did not include this amount.
	PrescriptionAmount int64 `json:"prescription_amount,omitempty"`
	// The type of healthcare transaction. `medical` for FSA/HSA-eligible healthcare purchases; `transit_for_healthcare` for FSA/HSA-eligible transit for healthcare purchases.
	PurchaseType IssuingAuthorizationHealthcarePurchaseType `json:"purchase_type,omitempty"`
	// Total FSA/HSA-eligible amount in the smallest currency unit.
	TotalQualifiedAmount int64 `json:"total_qualified_amount,omitempty"`
	// IIAS verification status from the merchant terminal. For Visa, this value will always be iias_verified. Defaults to not_verified when the network does not provide IIAS status.
	VerificationStatus IssuingAuthorizationHealthcareVerificationStatus `json:"verification_status,omitempty"`
	// Vision/optical sub-amount. Null if the merchant did not include this amount.
	VisionAmount int64 `json:"vision_amount,omitempty"`
}
type IssuingAuthorizationMerchantData struct {
	// A categorization of the seller's type of business. See our [merchant categories guide](https://docs.stripe.com/issuing/merchant-categories) for a list of possible values.
	Category string `json:"category"`
	// The merchant category code for the seller's business
	CategoryCode string `json:"category_code"`
	// City where the seller is located
	City string `json:"city"`
	// Country where the seller is located
	Country string `json:"country"`
	// Name of the seller
	Name string `json:"name"`
	// Identifier assigned to the seller by the card network. Different card networks may assign different network_id fields to the same merchant.
	NetworkID string `json:"network_id"`
	// The identifier of the payment facilitator (PayFac) that processed this authorization, as assigned by the card network. Null when the transaction was not processed through a PayFac.
	PaymentFacilitatorID string `json:"payment_facilitator_id,omitempty"`
	// Postal code where the seller is located
	PostalCode string `json:"postal_code"`
	// State where the seller is located
	State string `json:"state"`
	// The identifier of the sub-merchant involved in this authorization, as assigned by the payment facilitator. Null when the transaction was not processed through a PayFac or when no sub-merchant ID was provided.
	SubMerchantID string `json:"sub_merchant_id,omitempty"`
	// The seller's tax identification number. Currently populated for French merchants only.
	TaxID string `json:"tax_id"`
	// An ID assigned by the seller to the location of the sale.
	TerminalID string `json:"terminal_id"`
	// URL provided by the merchant on a 3DS request
	URL string `json:"url"`
}

// Details about the authorization, such as identifiers, set by the card network.
type IssuingAuthorizationNetworkData struct {
	// Country code of the acquirer assigned by the card network.
	AcquiringInstitutionCountry string `json:"acquiring_institution_country,omitempty"`
	// Identifier assigned to the acquirer by the card network. Sometimes this value is not provided by the network; in this case, the value will be `null`.
	AcquiringInstitutionID string `json:"acquiring_institution_id"`
	// Identifier assigned by the acquirer to track all messages related to this transaction.
	RetrievalReferenceNumber string `json:"retrieval_reference_number,omitempty"`
	// The System Trace Audit Number (STAN) is a 6-digit identifier assigned by the acquirer. Prefer `network_data.transaction_id` if present, unless you have special requirements.
	SystemTraceAuditNumber string `json:"system_trace_audit_number"`
	// Unique identifier for the authorization assigned by the card network used to match subsequent messages, disputes, and transactions.
	TransactionID string `json:"transaction_id"`
}

// The total amount to be held for this authorization request.
type IssuingAuthorizationPendingRequestHoldAmount struct {
	// Three-letter ISO currency code.
	Currency Currency `json:"currency"`
	// The amount in the smallest currency unit.
	Value int64 `json:"value"`
}

// Advisory estimate of total fees for this authorization request.
type IssuingAuthorizationPendingRequestHoldAmountDetailsEstimatedFee struct {
	// Three-letter ISO currency code.
	Currency Currency `json:"currency"`
	// The amount in the smallest currency unit.
	Value int64 `json:"value"`
}
type IssuingAuthorizationPendingRequestHoldAmountDetailsEstimatedFeeDetailAmount struct {
	// Three-letter ISO currency code.
	Currency Currency `json:"currency"`
	// The amount in the smallest currency unit.
	Value int64 `json:"value"`
}

// Details for a fee charged by a Connect application.
type IssuingAuthorizationPendingRequestHoldAmountDetailsEstimatedFeeDetailChargedByApplication struct {
	// Human-readable product name.
	FeatureName string `json:"feature_name"`
}
type IssuingAuthorizationPendingRequestHoldAmountDetailsEstimatedFeeDetailChargedBy struct {
	// Details for a fee charged by a Connect application.
	Application *IssuingAuthorizationPendingRequestHoldAmountDetailsEstimatedFeeDetailChargedByApplication `json:"application"`
	// The type of entity that charged this fee.
	Type string `json:"type"`
}

// Per-fee-type breakdown of the estimated fees for this authorization request.
type IssuingAuthorizationPendingRequestHoldAmountDetailsEstimatedFeeDetail struct {
	Amount    *IssuingAuthorizationPendingRequestHoldAmountDetailsEstimatedFeeDetailAmount    `json:"amount"`
	ChargedBy *IssuingAuthorizationPendingRequestHoldAmountDetailsEstimatedFeeDetailChargedBy `json:"charged_by"`
	// The category of this fee.
	Type string `json:"type"`
}
type IssuingAuthorizationPendingRequestHoldAmountDetailsNetwork struct {
	// Three-letter ISO currency code.
	Currency Currency `json:"currency"`
	// The amount in the smallest currency unit.
	Value int64 `json:"value"`
}

// The reserve amount held for this authorization. Present for certain MCCs that may have overcaptures.
type IssuingAuthorizationPendingRequestHoldAmountDetailsReserve struct {
	// Three-letter ISO currency code.
	Currency Currency `json:"currency"`
	// The amount in the smallest currency unit.
	Value int64 `json:"value"`
}

// Breakdown of the amounts contributing to hold_amount.
type IssuingAuthorizationPendingRequestHoldAmountDetails struct {
	// Advisory estimate of total fees for this authorization request.
	EstimatedFee *IssuingAuthorizationPendingRequestHoldAmountDetailsEstimatedFee `json:"estimated_fee"`
	// Per-fee-type breakdown of the estimated fees for this authorization request.
	EstimatedFeeDetails []*IssuingAuthorizationPendingRequestHoldAmountDetailsEstimatedFeeDetail `json:"estimated_fee_details"`
	Network             *IssuingAuthorizationPendingRequestHoldAmountDetailsNetwork              `json:"network"`
	// The reserve amount held for this authorization. Present for certain MCCs that may have overcaptures.
	Reserve *IssuingAuthorizationPendingRequestHoldAmountDetailsReserve `json:"reserve"`
}

// The pending authorization request. This field will only be non-null during an `issuing_authorization.request` webhook.
type IssuingAuthorizationPendingRequest struct {
	// The additional amount Stripe will hold if the authorization is approved, in the card's [currency](https://docs.stripe.com/api#issuing_authorization_object-pending-request-currency) and in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	Amount int64 `json:"amount"`
	// Detailed breakdown of amount components. These amounts are denominated in `currency` and in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	AmountDetails *IssuingAuthorizationAmountDetails `json:"amount_details"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// The total amount to be held for this authorization request.
	HoldAmount *IssuingAuthorizationPendingRequestHoldAmount `json:"hold_amount,omitempty"`
	// Breakdown of the amounts contributing to hold_amount.
	HoldAmountDetails *IssuingAuthorizationPendingRequestHoldAmountDetails `json:"hold_amount_details,omitempty"`
	// If set `true`, you may provide [amount](https://docs.stripe.com/api/issuing/authorizations/approve#approve_issuing_authorization-amount) to approve a lower amount than requested. You can't approve more than the requested amount, except for [fuel dispenser status checks](https://docs.stripe.com/issuing/purchases/authorizations#fuel-dispenser-authorizations).
	IsAmountControllable bool `json:"is_amount_controllable"`
	// The amount the merchant is requesting to be authorized in the `merchant_currency`. The amount is in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	MerchantAmount int64 `json:"merchant_amount"`
	// The local currency the merchant is requesting to authorize.
	MerchantCurrency Currency `json:"merchant_currency"`
	// The card network's estimate of the likelihood that an authorization is fraudulent. Takes on values between 1 and 99.
	NetworkRiskScore int64 `json:"network_risk_score"`
}

// Details about the authorization specific to product eligibility inquiries. This field is only populated for `product_eligibility_inquiry` type authorizations.
type IssuingAuthorizationProductEligibilityInquiry struct {
	// The anticipated amount that merchants can send before a payment authorization, in the smallest currency unit.
	AnticipatedAmount int64 `json:"anticipated_amount"`
	// The currency of the anticipated amount that merchants can send before a payment authorization.
	AnticipatedCurrency Currency `json:"anticipated_currency"`
}

// Redaction status of this authorization. If the authorization is not redacted, this field will be null.
type IssuingAuthorizationRedaction struct {
	// Indicates whether this object and its related objects have been redacted or not.
	Status IssuingAuthorizationRedactionStatus `json:"status"`
}

// The total amount that was held for this authorization request.
type IssuingAuthorizationRequestHistoryHoldAmount struct {
	// Three-letter ISO currency code.
	Currency Currency `json:"currency"`
	// The amount in the smallest currency unit.
	Value int64 `json:"value"`
}

// Advisory estimate of total fees for this authorization request.
type IssuingAuthorizationRequestHistoryHoldAmountDetailsEstimatedFee struct {
	// Three-letter ISO currency code.
	Currency Currency `json:"currency"`
	// The amount in the smallest currency unit.
	Value int64 `json:"value"`
}
type IssuingAuthorizationRequestHistoryHoldAmountDetailsEstimatedFeeDetailAmount struct {
	// Three-letter ISO currency code.
	Currency Currency `json:"currency"`
	// The amount in the smallest currency unit.
	Value int64 `json:"value"`
}

// Details for a fee charged by a Connect application.
type IssuingAuthorizationRequestHistoryHoldAmountDetailsEstimatedFeeDetailChargedByApplication struct {
	// Human-readable product name.
	FeatureName string `json:"feature_name"`
}
type IssuingAuthorizationRequestHistoryHoldAmountDetailsEstimatedFeeDetailChargedBy struct {
	// Details for a fee charged by a Connect application.
	Application *IssuingAuthorizationRequestHistoryHoldAmountDetailsEstimatedFeeDetailChargedByApplication `json:"application"`
	// The type of entity that charged this fee.
	Type string `json:"type"`
}

// Per-fee-type breakdown of the estimated fees for this authorization request.
type IssuingAuthorizationRequestHistoryHoldAmountDetailsEstimatedFeeDetail struct {
	Amount    *IssuingAuthorizationRequestHistoryHoldAmountDetailsEstimatedFeeDetailAmount    `json:"amount"`
	ChargedBy *IssuingAuthorizationRequestHistoryHoldAmountDetailsEstimatedFeeDetailChargedBy `json:"charged_by"`
	// The category of this fee.
	Type string `json:"type"`
}
type IssuingAuthorizationRequestHistoryHoldAmountDetailsNetwork struct {
	// Three-letter ISO currency code.
	Currency Currency `json:"currency"`
	// The amount in the smallest currency unit.
	Value int64 `json:"value"`
}

// The reserve amount held for this authorization. Present for certain MCCs that may have overcaptures.
type IssuingAuthorizationRequestHistoryHoldAmountDetailsReserve struct {
	// Three-letter ISO currency code.
	Currency Currency `json:"currency"`
	// The amount in the smallest currency unit.
	Value int64 `json:"value"`
}

// Breakdown of the amounts contributing to hold_amount.
type IssuingAuthorizationRequestHistoryHoldAmountDetails struct {
	// Advisory estimate of total fees for this authorization request.
	EstimatedFee *IssuingAuthorizationRequestHistoryHoldAmountDetailsEstimatedFee `json:"estimated_fee"`
	// Per-fee-type breakdown of the estimated fees for this authorization request.
	EstimatedFeeDetails []*IssuingAuthorizationRequestHistoryHoldAmountDetailsEstimatedFeeDetail `json:"estimated_fee_details"`
	Network             *IssuingAuthorizationRequestHistoryHoldAmountDetailsNetwork              `json:"network"`
	// The reserve amount held for this authorization. Present for certain MCCs that may have overcaptures.
	Reserve *IssuingAuthorizationRequestHistoryHoldAmountDetailsReserve `json:"reserve"`
}

// Mastercard identifier for each authorization request.
type IssuingAuthorizationRequestHistoryNetworkDataTraceID struct {
	// The unique reference number within the specified financial network on the specified network date.
	BanknetReferenceNumber string `json:"banknet_reference_number"`
	// The identifier of the program or service.
	FinancialNetworkCode string `json:"financial_network_code"`
	// The card network's record date for this authorization.
	NetworkDate string `json:"network_date"`
}

// Details about the authorization request, such as identifiers, set by the card network.
type IssuingAuthorizationRequestHistoryNetworkData struct {
	// Mastercard identifier for each authorization request.
	TraceID *IssuingAuthorizationRequestHistoryNetworkDataTraceID `json:"trace_id"`
}

// History of every time a `pending_request` authorization was approved/declined, either by you directly or by Stripe (e.g. based on your spending_controls). If the merchant changes the authorization by performing an incremental authorization, you can look at this field to see the previous requests for the authorization. This field can be helpful in determining why a given authorization was approved/declined.
type IssuingAuthorizationRequestHistory struct {
	// The `pending_request.amount` at the time of the request, presented in your card's currency and in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal). Stripe held this amount from your account to fund the authorization if the request was approved.
	Amount int64 `json:"amount"`
	// Detailed breakdown of amount components. These amounts are denominated in `currency` and in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	AmountDetails *IssuingAuthorizationAmountDetails `json:"amount_details"`
	// Whether this request was approved.
	Approved bool `json:"approved"`
	// A code created by Stripe which is shared with the merchant to validate the authorization. This field will be populated if the authorization message was approved. The code typically starts with the letter "S", followed by a six-digit number. For example, "S498162". Please note that the code is not guaranteed to be unique across authorizations.
	AuthorizationCode string `json:"authorization_code"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// The total amount that was held for this authorization request.
	HoldAmount *IssuingAuthorizationRequestHistoryHoldAmount `json:"hold_amount,omitempty"`
	// Breakdown of the amounts contributing to hold_amount.
	HoldAmountDetails *IssuingAuthorizationRequestHistoryHoldAmountDetails `json:"hold_amount_details,omitempty"`
	// The `pending_request.merchant_amount` at the time of the request, presented in the `merchant_currency` and in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	MerchantAmount int64 `json:"merchant_amount"`
	// The currency that was collected by the merchant and presented to the cardholder for the authorization. Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	MerchantCurrency Currency `json:"merchant_currency"`
	// Details about the authorization request, such as identifiers, set by the card network.
	NetworkData *IssuingAuthorizationRequestHistoryNetworkData `json:"network_data,omitempty"`
	// The network-specific response code associated with the authorization decision for this authorization request. The value is a Visa or Mastercard response code depending on the network over which the authorization was routed.
	NetworkResponseCode string `json:"network_response_code,omitempty"`
	// The card network's estimate of the likelihood that an authorization is fraudulent. Takes on values between 1 and 99.
	NetworkRiskScore int64 `json:"network_risk_score"`
	// When an authorization is approved or declined by you or by Stripe, this field provides additional detail on the reason for the outcome.
	Reason IssuingAuthorizationRequestHistoryReason `json:"reason"`
	// If the `request_history.reason` is `webhook_error` because the direct webhook response is invalid (for example, parsing errors or missing parameters), we surface a more detailed error message via this field.
	ReasonMessage string `json:"reason_message"`
	// Time when the card network received an authorization request from the acquirer in UTC. Referred to by networks as transmission time.
	RequestedAt int64 `json:"requested_at"`
}

// Details about the cardholder verification outcome at the terminal.
type IssuingAuthorizationTerminalData struct {
	// The method used to confirm the cardholder's identity.
	CardholderVerificationResult IssuingAuthorizationTerminalDataCardholderVerificationResult `json:"cardholder_verification_result"`
}
type IssuingAuthorizationTokenDetailsNetworkDataDevice struct {
	// An identifier for the device used during wallet provisioning.
	DeviceID string `json:"device_id,omitempty"`
	// The IP address of the device at provisioning time.
	IPAddress string `json:"ip_address,omitempty"`
	// The ISO 639-1 language code of the device associated with the tokenization request.
	Language IssuingAuthorizationTokenDetailsNetworkDataDeviceLanguage `json:"language,omitempty"`
	// The phone number of the device used for tokenization.
	PhoneNumber string `json:"phone_number,omitempty"`
}
type IssuingAuthorizationTokenDetailsNetworkDataMastercard struct {
	// A unique reference ID from the network to represent the card account number.
	CardReferenceID string `json:"card_reference_id,omitempty"`
	// The network-unique identifier for the token.
	TokenReferenceID string `json:"token_reference_id"`
	// The ID of the entity requesting tokenization.
	TokenRequestorID string `json:"token_requestor_id"`
}
type IssuingAuthorizationTokenDetailsNetworkDataVisa struct {
	// A unique reference ID from the network to represent the card account number.
	CardReferenceID string `json:"card_reference_id,omitempty"`
	// The network's recommendation to Stripe for this token activation request.
	TokenDecisionRecommendation IssuingAuthorizationTokenDetailsNetworkDataVisaTokenDecisionRecommendation `json:"token_decision_recommendation,omitempty"`
	// The network-unique identifier for the token.
	TokenReferenceID string `json:"token_reference_id"`
	// The ID of the entity requesting tokenization.
	TokenRequestorID string `json:"token_requestor_id"`
	// Degree of risk associated with the token between `01` and `99`, with higher number indicating higher risk. A `00` value indicates the token was not scored by Visa.
	TokenRiskScore string `json:"token_risk_score,omitempty"`
	// The ID of the token service provider, specific to Visa.
	TokenServiceProviderID string `json:"token_service_provider_id,omitempty"`
}
type IssuingAuthorizationTokenDetailsNetworkDataWalletProvider struct {
	// An evaluation on the trustworthiness of the wallet account between 1 and 5. A higher score indicates more trustworthy.
	AccountTrustScore int64 `json:"account_trust_score,omitempty"`
	// The method used for tokenizing a card.
	CardNumberSource IssuingAuthorizationTokenDetailsNetworkDataWalletProviderCardNumberSource `json:"card_number_source,omitempty"`
	// An evaluation on the trustworthiness of the device. A higher score indicates more trustworthy.
	DeviceTrustScore int64 `json:"device_trust_score,omitempty"`
	// The reasons for suggested tokenization given by the card network.
	ReasonCodes []IssuingAuthorizationTokenDetailsNetworkDataWalletProviderReasonCode `json:"reason_codes,omitempty"`
	// The recommendation on responding to the tokenization request.
	SuggestedDecision IssuingAuthorizationTokenDetailsNetworkDataWalletProviderSuggestedDecision `json:"suggested_decision,omitempty"`
}
type IssuingAuthorizationTokenDetailsNetworkData struct {
	Device     *IssuingAuthorizationTokenDetailsNetworkDataDevice     `json:"device,omitempty"`
	Mastercard *IssuingAuthorizationTokenDetailsNetworkDataMastercard `json:"mastercard,omitempty"`
	// The card network for this token.
	Type           IssuingAuthorizationTokenDetailsNetworkDataType            `json:"type"`
	Visa           *IssuingAuthorizationTokenDetailsNetworkDataVisa           `json:"visa,omitempty"`
	WalletProvider *IssuingAuthorizationTokenDetailsNetworkDataWalletProvider `json:"wallet_provider,omitempty"`
}
type IssuingAuthorizationTokenDetails struct {
	// The card associated with this token.
	Card string `json:"card"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// The hashed ID derived from the device ID from the card network associated with the token.
	DeviceFingerprint string                                       `json:"device_fingerprint,omitempty"`
	NetworkData       *IssuingAuthorizationTokenDetailsNetworkData `json:"network_data,omitempty"`
	// The decision made during token provisioning.
	ProvisioningDecision IssuingAuthorizationTokenDetailsProvisioningDecision `json:"provisioning_decision,omitempty"`
	// The type of the token, indicating how it is used.
	TokenType IssuingAuthorizationTokenDetailsTokenType `json:"token_type,omitempty"`
}

// [Treasury](https://docs.stripe.com/api/treasury) details related to this authorization if it was created on a [FinancialAccount](https://docs.stripe.com/api/treasury/financial_accounts).
type IssuingAuthorizationTreasury struct {
	// The array of [ReceivedCredits](https://docs.stripe.com/api/treasury/received_credits) associated with this authorization
	ReceivedCredits []string `json:"received_credits"`
	// The array of [ReceivedDebits](https://docs.stripe.com/api/treasury/received_debits) associated with this authorization
	ReceivedDebits []string `json:"received_debits"`
	// The Treasury [Transaction](https://docs.stripe.com/api/treasury/transactions) associated with this authorization
	Transaction string `json:"transaction"`
}

// The exemption applied to this authorization.
type IssuingAuthorizationVerificationDataAuthenticationExemption struct {
	// The entity that requested the exemption, either the acquiring merchant or the Issuing user.
	ClaimedBy IssuingAuthorizationVerificationDataAuthenticationExemptionClaimedBy `json:"claimed_by"`
	// The specific exemption claimed for this authorization.
	Type IssuingAuthorizationVerificationDataAuthenticationExemptionType `json:"type"`
}

// 3D Secure details.
type IssuingAuthorizationVerificationDataThreeDSecure struct {
	// The outcome of the 3D Secure authentication request.
	Result IssuingAuthorizationVerificationDataThreeDSecureResult `json:"result"`
}
type IssuingAuthorizationVerificationData struct {
	// Whether the cardholder provided an address first line and if it matched the cardholder's `billing.address.line1`.
	AddressLine1Check IssuingAuthorizationVerificationDataCheck `json:"address_line1_check"`
	// Whether the cardholder provided a postal code and if it matched the cardholder's `billing.address.postal_code`.
	AddressPostalCodeCheck IssuingAuthorizationVerificationDataCheck `json:"address_postal_code_check"`
	// The exemption applied to this authorization.
	AuthenticationExemption *IssuingAuthorizationVerificationDataAuthenticationExemption `json:"authentication_exemption"`
	// Whether the cardholder provided a CVC and if it matched Stripe's record.
	CVCCheck IssuingAuthorizationVerificationDataCheck `json:"cvc_check"`
	// Whether the cardholder provided an expiry date and if it matched Stripe's record.
	ExpiryCheck IssuingAuthorizationVerificationDataCheck `json:"expiry_check"`
	// The postal code submitted as part of the authorization used for postal code verification.
	PostalCode string `json:"postal_code"`
	// 3D Secure details.
	ThreeDSecure *IssuingAuthorizationVerificationDataThreeDSecure `json:"three_d_secure"`
}

// When an [issued card](https://docs.stripe.com/issuing) is used to make a purchase, an Issuing `Authorization`
// object is created. [Authorizations](https://docs.stripe.com/issuing/purchases/authorizations) must be approved for the
// purchase to be completed successfully.
//
// Related guide: [Issued card authorizations](https://docs.stripe.com/issuing/purchases/authorizations)
type IssuingAuthorization struct {
	APIResource
	// The total amount that was authorized or rejected. This amount is in `currency` and in the [smallest currency unit](https://stripe.com/docs/currencies#zero-decimal). `amount` should be the same as `merchant_amount`, unless `currency` and `merchant_currency` are different.
	Amount int64 `json:"amount"`
	// Detailed breakdown of amount components. These amounts are denominated in `currency` and in the [smallest currency unit](https://docs.stripe.com/currencies#zero-decimal).
	AmountDetails *IssuingAuthorizationAmountDetails `json:"amount_details"`
	// Whether the authorization has been approved.
	Approved bool `json:"approved"`
	// Details about ATM activity, such as the ATM name and location. Present only for ATM transactions (MCC 6011) on supported networks; null otherwise.
	AtmData *IssuingAuthorizationAtmData `json:"atm_data,omitempty"`
	// How the card details were provided.
	AuthorizationMethod IssuingAuthorizationAuthorizationMethod `json:"authorization_method"`
	BalanceResponse     *IssuingAuthorizationBalanceResponse    `json:"balance_response,omitempty"`
	// List of balance transactions associated with this authorization.
	BalanceTransactions []*BalanceTransaction `json:"balance_transactions"`
	// You can [create physical or virtual cards](https://docs.stripe.com/issuing) that are issued to cardholders.
	Card *IssuingCard `json:"card"`
	// The cardholder to whom this authorization belongs.
	Cardholder *IssuingCardholder `json:"cardholder"`
	// Whether the card was present at the point of sale for the authorization.
	CardPresence IssuingAuthorizationCardPresence `json:"card_presence"`
	// Time at which the object was created. Measured in seconds since the Unix epoch.
	Created int64 `json:"created"`
	// Array of onchain crypto transactions linked to this resource.
	CryptoTransactions []*IssuingAuthorizationCryptoTransaction `json:"crypto_transactions,omitempty"`
	// The currency of the cardholder. This currency can be different from the currency presented at authorization and the `merchant_currency` field on this authorization. Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	Currency Currency `json:"currency"`
	// Enriched merchant data for this authorization.
	EnrichedMerchantData *IssuingAuthorizationEnrichedMerchantData `json:"enriched_merchant_data,omitempty"`
	// Fleet-specific information for authorizations using Fleet cards.
	Fleet *IssuingAuthorizationFleet `json:"fleet"`
	// Details about the flexible credential options for this authorization. This is only populated when enrolled to flex credentials
	FlexibleCredential *IssuingAuthorizationFlexibleCredential `json:"flexible_credential,omitempty"`
	// Fraud challenges sent to the cardholder, if this authorization was declined for fraud risk reasons.
	FraudChallenges []*IssuingAuthorizationFraudChallenge `json:"fraud_challenges,omitempty"`
	// Information about fuel that was purchased with this transaction. Typically this information is received from the merchant after the authorization has been approved and the fuel dispensed.
	Fuel *IssuingAuthorizationFuel `json:"fuel"`
	// Information about the list of fuel items that were purchased with this transaction. Typically this information is received from the merchant after the authorization has been approved and the fuel dispensed.
	Fuels []*IssuingAuthorizationFuels `json:"fuels,omitempty"`
	// Details about the IIAS FSA/HSA healthcare amounts on this authorization.
	Healthcare *IssuingAuthorizationHealthcare `json:"healthcare,omitempty"`
	// Unique identifier for the object.
	ID string `json:"id"`
	// If the object exists in live mode, the value is `true`. Otherwise, the value is `false`, including for objects in a sandbox.
	Livemode bool `json:"livemode"`
	// The total amount that was authorized or rejected. This amount is in the `merchant_currency` and in the [smallest currency unit](https://stripe.com/docs/currencies#zero-decimal). `merchant_amount` should be the same as `amount`, unless `merchant_currency` and `currency` are different.
	MerchantAmount int64 `json:"merchant_amount"`
	// The exchange rate used by the network to convert the `merchant_amount` to `amount`. The `merchant_amount` multiplied with this rate will equal to the `amount`.
	MerchantAmountExchangeRate float64 `json:"merchant_amount_exchange_rate,omitempty"`
	// The local currency that was presented to the cardholder for the authorization. This currency can be different from the cardholder currency and the `currency` field on this authorization. Three-letter [ISO currency code](https://www.iso.org/iso-4217-currency-codes.html), in lowercase. Must be a [supported currency](https://stripe.com/docs/currencies).
	MerchantCurrency Currency                          `json:"merchant_currency"`
	MerchantData     *IssuingAuthorizationMerchantData `json:"merchant_data"`
	// Set of [key-value pairs](https://docs.stripe.com/api/metadata) that you can attach to an object. This can be useful for storing additional information about the object in a structured format.
	Metadata map[string]string `json:"metadata"`
	// Details about the authorization, such as identifiers, set by the card network.
	NetworkData *IssuingAuthorizationNetworkData `json:"network_data"`
	// String representing the object's type. Objects of the same type share the same value.
	Object string `json:"object"`
	// The pending authorization request. This field will only be non-null during an `issuing_authorization.request` webhook.
	PendingRequest *IssuingAuthorizationPendingRequest `json:"pending_request"`
	// The point-of-sale initiation condition. This is null when the card network did not provide one.
	PosCondition IssuingAuthorizationPosCondition `json:"pos_condition,omitempty"`
	// Details about the authorization specific to product eligibility inquiries. This field is only populated for `product_eligibility_inquiry` type authorizations.
	ProductEligibilityInquiry *IssuingAuthorizationProductEligibilityInquiry `json:"product_eligibility_inquiry,omitempty"`
	// Redaction status of this authorization. If the authorization is not redacted, this field will be null.
	Redaction *IssuingAuthorizationRedaction `json:"redaction,omitempty"`
	// History of every time a `pending_request` authorization was approved/declined, either by you directly or by Stripe (e.g. based on your spending_controls). If the merchant changes the authorization by performing an incremental authorization, you can look at this field to see the previous requests for the authorization. This field can be helpful in determining why a given authorization was approved/declined.
	RequestHistory []*IssuingAuthorizationRequestHistory `json:"request_history"`
	// The current status of the authorization in its lifecycle.
	Status IssuingAuthorizationStatus `json:"status"`
	// Details about the cardholder verification outcome at the terminal.
	TerminalData *IssuingAuthorizationTerminalData `json:"terminal_data,omitempty"`
	// [Token](https://docs.stripe.com/api/issuing/tokens/object) object used for this authorization. If a network token was not used for this authorization, this field will be null.
	Token        *IssuingToken                     `json:"token,omitempty"`
	TokenDetails *IssuingAuthorizationTokenDetails `json:"token_details,omitempty"`
	// List of [transactions](https://docs.stripe.com/api/issuing/transactions) associated with this authorization.
	Transactions []*IssuingTransaction `json:"transactions"`
	// [Treasury](https://docs.stripe.com/api/treasury) details related to this authorization if it was created on a [FinancialAccount](https://docs.stripe.com/api/treasury/financial_accounts).
	Treasury *IssuingAuthorizationTreasury `json:"treasury,omitempty"`
	// The type of the authorization, whether it is for a payment or another type.
	Type             IssuingAuthorizationType              `json:"type,omitempty"`
	VerificationData *IssuingAuthorizationVerificationData `json:"verification_data"`
	// Whether the authorization bypassed fraud risk checks because the cardholder has previously completed a fraud challenge on a similar high-risk authorization from the same merchant.
	VerifiedByFraudChallenge bool `json:"verified_by_fraud_challenge"`
	// The digital wallet used for this transaction. One of `apple_pay`, `google_pay`, or `samsung_pay`. Will populate as `null` when no digital wallet was utilized.
	Wallet IssuingAuthorizationWallet `json:"wallet"`
}

// IssuingAuthorizationList is a list of Authorizations as retrieved from a list endpoint.
type IssuingAuthorizationList struct {
	APIResource
	ListMeta
	Data []*IssuingAuthorization `json:"data"`
}

// UnmarshalJSON handles deserialization of an IssuingAuthorization.
// This custom unmarshaling is needed because the resulting
// property may be an id or the full struct if it was expanded.
func (i *IssuingAuthorization) UnmarshalJSON(data []byte) error {
	if id, ok := ParseID(data); ok {
		i.ID = id
		return nil
	}

	type issuingAuthorization IssuingAuthorization
	var v issuingAuthorization
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	*i = IssuingAuthorization(v)
	return nil
}
