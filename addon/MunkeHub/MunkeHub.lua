-- MunkeHub v0.8.57 — private guild hub addon for Munkeklubben (WoW: Forever, RPPVP)
--
-- Two data paths (WoW addons CANNOT do HTTP):
--   1. OWN stats  -> SavedVariables (syncJSON)  -> helper exe uploads
--   2. GUILD relay -> CHAT_MSG_ADDON broadcast   -> Emil's helper uploads
--      (friends only need this addon — nothing to run)
local ADDON_NAME = ...

local PREFIX = "MUNKEHUB"
local RELAY_MAX = 50              -- max relayed members kept
local BROADCAST_INTERVAL = 300    -- seconds between guild broadcasts

local defaults = {
    apiURL = "",     -- legacy (unused — the helper handles the API address)
    syncJSON = "",   -- own stats payload (read by the helper)
    detailJSON = "", -- deep detail: spec/zone/gear (helper path ONLY — too big for relay)
    relayJSON = "",  -- relayed guild stats array (read by the helper)
    bagsJSON = "",   -- bag contents aggregated by itemID (helper path ONLY)
    questJSON = "",  -- quest log + objectives (helper path ONLY — Quests tab)
    recipesJSON = "", -- learned recipe spell IDs (helper path ONLY — Guides tab)
    craftJSON = "",  -- profession skill + Legacy talent ranks (helper path ONLY)
    legacyTreeIDs = {}, -- trait tree ids that matched Legacy talents (cache)
    ahScanJSON = "", -- full auction house scan (helper path ONLY — Gold tab)
    ahScanAt = 0,    -- last successful scan (time())
    snipeJSON = "",  -- live browse-poll prices for watched items (helper path ONLY)
    snipeAt = 0,     -- last snipe poll (time())
    pvpJSON = "",    -- own honor/HK/rank/BG/zone payload (helper path ONLY)
    pvpKillsJSON = "", -- witnessed kill feed (helper path ONLY)
    pvpBGJSON = "",  -- battleground results (helper path ONLY)
    pvpKills = {},   -- rolling kill buffer (SavedVariables)
    pvpBGs = {},     -- rolling battleground buffer (SavedVariables)
    pvpZones = {},   -- zone -> {kills, deaths} heatmap
    pvpBG = {},      -- lifetime BG counters {wins, losses, kb, deaths}
    pvpDay = "",     -- "YYYY-MM-DD" the honor baseline was taken
    pvpDayBase = 0,  -- honor balance at the start of that day
    snipeWanted = {}, -- item ids to snipe (helper injects while WoW is closed)
    snipeTargets = {}, -- id -> alert price in copper (helper injects; 0 = watch only)
    ahOpen = false,  -- is the in-game AH window open right now? (helper reads)
    chatlog = true,  -- keep WoW chat logging on (helper tails it for the AI RP coach)
    minimapAngle = 220, -- minimap button position (degrees)
    -- settings (toggled in the in-game options panel)
    autoScanAH = true,   -- scan the AH automatically when the window opens
    liveFlush = true,    -- write SavedVariables every 30s (no /reload needed)
    snipeAlerts = true,  -- toast + sound when a watched item hits its target
    showMinimap = true,  -- show the minimap button
    bagTooltips = true,  -- show AH value on bag item tooltips
}

local function Print(msg)
    print("|cff00ff96MunkeHub|r " .. tostring(msg))
end

-- Forward declarations (defined further down, used by earlier handlers)
local RosterWindow
local MiniBtn
local liveFlushTicker
local bagTooltipsHooked
local BuildPvpJSON
local BuildPvpKillsJSON
local BuildPvpBGJSON

-- copper -> "12g 40s 3c" (drops zero parts)
local function fmtGold(copper)
    copper = tonumber(copper) or 0
    local g = math.floor(copper / 10000)
    local s = math.floor((copper % 10000) / 100)
    local c = copper % 100
    if g > 0 then return string.format("%dg %02ds", g, s) end
    if s > 0 then return string.format("%ds %02dc", s, c) end
    return string.format("%dc", c)
end

-- item name by id (C_Item in Forever, bare global as fallback)
local function ItemName(id)
    if not id then return nil end
    local ok, name = pcall(function()
        if C_Item and C_Item.GetItemInfo then return C_Item.GetItemInfo(id) end
        if GetItemInfo then return GetItemInfo(id) end
    end)
    if ok and type(name) == "string" and name ~= "" then return name end
    return nil
end

-- ---------------------------------------------------------------------------
-- Stats collection — stored in SavedVariables, picked up by the helper exe
-- (WoW addons cannot do HTTP, so the helper bridges file -> API)
-- ---------------------------------------------------------------------------
-- WoW: Forever has first + last names. UnitNameUnmodified returns them as
-- two values when surnames are separate (see LibLatency/LibDurability).
-- `name` stays the row key (first name only) so UNIQUE(name, realm) never
-- changes — last_name is display-only.
local function LastName()
    if UnitNameUnmodified then
        local _, last = UnitNameUnmodified("player")
        if type(last) == "string" and last ~= "" then return last end
    end
    return ""
end

-- Blizzard character ID from the GUID (Player-6951-00EB3BEC -> 15416300).
-- The website builds the 3D model render URL from it.
local function BlizzardID()
    if not UnitGUID then return 0 end
    local guid = UnitGUID("player")
    if type(guid) ~= "string" then return 0 end
    local hex = guid:match("-([0-9A-Fa-f]+)$")
    if not hex then return 0 end
    return tonumber(hex, 16) or 0
end

-- Professions: primary 2 + cooking + fishing.
-- GetProfessions() -> prof1, prof2, archaeology, fishing, cooking;
-- GetProfessionInfo(index) -> name, icon, skillLevel, ... (verified in
-- RSProfessionDB.lua / QuestieTrace — bare globals exist in Forever).
-- Feeds the guild profession list + the MunkeHub AI auction advisor.
local function ProfessionList()
    if not GetProfessions then return {} end
    local p1, p2, _, fishing, cooking = GetProfessions()
    -- NOTE: build the index list manually — ipairs() stops at the first nil,
    -- so a table constructor with holes would drop later professions.
    local idxs = {}
    if p1 then idxs[#idxs + 1] = p1 end
    if p2 then idxs[#idxs + 1] = p2 end
    if cooking then idxs[#idxs + 1] = cooking end
    if fishing then idxs[#idxs + 1] = fishing end
    local out = {}
    for _, idx in ipairs(idxs) do
        if GetProfessionInfo then
            local name, _, skill = GetProfessionInfo(idx)
            if type(name) == "string" and name ~= "" then
                out[#out + 1] = { name = name, level = tonumber(skill) or 0 }
            end
        end
    end
    return out
end

local function BuildProfessions()
    local names = {}
    for _, p in ipairs(ProfessionList()) do
        names[#names + 1] = p.name
    end
    return table.concat(names, ",")
end

-- "Tailoring:225,Enchanting:5" — skill levels for the Guides tab
-- ("you're at 127/300, remaining cost: ~41g").
local function BuildProfLevels()
    local parts = {}
    for _, p in ipairs(ProfessionList()) do
        parts[#parts + 1] = p.name .. ":" .. p.level
    end
    return table.concat(parts, ",")
end

-- extras=true adds professions + gold (helper path always wants them).
-- The relay path passes extras=false when the message would exceed the
-- 240-byte addon limit — losing professions beats losing the whole relay.
local function BuildSyncJSON(extras)
    local name = UnitName("player") or ""
    local lastName = LastName()
    local realm = GetRealmName() or ""
    local bid = BlizzardID()
    local race = UnitRace("player") or ""
    local class = select(2, UnitClass("player")) or ""
    local level = UnitLevel("player") or 0
    local gold = GetMoney and GetMoney() or 0
    local ilvl = 0
    if GetAverageItemLevel then
        local overall = GetAverageItemLevel()
        if type(overall) == "number" then ilvl = math.floor(overall * 10) / 10 end
    end
    -- Manual JSON: values are game-provided strings, escape quotes/backslashes
    local function esc(s)
        return (tostring(s):gsub('[\\"]', function(c) return "\\" .. c end))
    end
    if extras then
        return string.format(
            '{"name":"%s","last_name":"%s","realm":"%s","race":"%s","class":"%s","level":%d,"ilvl":%s,"bid":%d,"professions":"%s","prof_levels":"%s","gold":%d}',
            esc(name), esc(lastName), esc(realm), esc(race), esc(class), level, tostring(ilvl), bid,
            esc(BuildProfessions()), esc(BuildProfLevels()), gold)
    end
    return string.format(
        '{"name":"%s","last_name":"%s","realm":"%s","race":"%s","class":"%s","level":%d,"ilvl":%s,"bid":%d}',
        esc(name), esc(lastName), esc(realm), esc(race), esc(class), level, tostring(ilvl), bid)
end

-- Deep detail for the expandable roster rows. NEVER relayed (240-byte cap) —
-- only the helper uploads this via SavedVariables.
local GEAR_SLOTS = {
    [1] = "Head", [2] = "Neck", [3] = "Shoulder", [4] = "Shirt",
    [5] = "Chest", [6] = "Waist", [7] = "Legs", [8] = "Feet",
    [9] = "Wrist", [10] = "Hands", [11] = "Ring1", [12] = "Ring2",
    [13] = "Trinket1", [14] = "Trinket2", [15] = "Back",
    [16] = "MainHand", [17] = "OffHand", [18] = "Ranged", [19] = "Tabard",
}

-- WoW: Forever uses the modern API namespaces (C_Item, C_SpecializationInfo).
-- The bare globals (GetItemInfoInstant, GetInventoryItemLevel, GetPlayedTime,
-- GetInventoryItemQuality) DO NOT EXIST here — guarding on them silently
-- produced empty icons/ilvl/spec/played for every character.
local function GetSpecIndex()
    if C_SpecializationInfo and C_SpecializationInfo.GetSpecialization then
        return C_SpecializationInfo.GetSpecialization()
    end
    if GetSpecialization then return GetSpecialization() end
    return nil
end

local function GetSpecName(idx)
    if not idx then return "" end
    if C_SpecializationInfo and C_SpecializationInfo.GetSpecializationInfo then
        local _, name = C_SpecializationInfo.GetSpecializationInfo(idx)
        if name then return name end
    end
    if GetSpecializationInfo then
        local _, name = GetSpecializationInfo(idx)
        if name then return name end
    end
    return ""
end

-- Spec icon as a texture FILEID (4th return) — foreverdb serves it.
local function GetSpecIcon(idx)
    if not idx then return 0 end
    local fn
    if C_SpecializationInfo and C_SpecializationInfo.GetSpecializationInfo then
        fn = C_SpecializationInfo.GetSpecializationInfo
    elseif GetSpecializationInfo then
        fn = GetSpecializationInfo
    end
    if not fn then return 0 end
    local _, _, _, icon = fn(idx)
    return tonumber(icon) or 0
end

local function BuildDetailJSON()
    local function esc(s)
        return (tostring(s):gsub('[\\"]', function(c) return "\\" .. c end))
    end

    -- specialization (+ its icon fileID for the website avatar)
    local specIdx = GetSpecIndex()
    local spec = GetSpecName(specIdx)
    local specIcon = GetSpecIcon(specIdx)

    -- location
    local zone = GetZoneText() or ""

    -- played time (seconds) — async: RequestTimePlayed() fires TIME_PLAYED_MSG,
    -- the handler stores it in MunkeHubDB.played and rebuilds detailJSON.
    local played = tonumber(MunkeHubDB and MunkeHubDB.played) or 0

    -- gear: slot, name, ilvl, quality, icon
    local gear = {}
    for slot, slotName in pairs(GEAR_SLOTS) do
        local link = GetInventoryItemLink("player", slot)
        if link then
            local name = link:match("|h%[(.-)%]|h") or ""
            local itemID = tonumber(link:match("item:(%d+)")) or 0

            local ilvl = 0
            if C_Item and C_Item.GetDetailedItemLevelInfo then
                ilvl = C_Item.GetDetailedItemLevelInfo(link) or 0
            end

            local q = 0
            if C_Item and C_Item.GetItemQualityByID then
                q = C_Item.GetItemQualityByID(itemID) or 0
            end

            -- The game only exposes icon FILEIDS (numbers like 134592),
            -- never texture names. foreverdb.net serves icons keyed by that
            -- same fileID, so we send it; itemID stays as a fallback source.
            -- NOTE: select(5, ...) returns ALL remaining values, and
            -- tonumber(v, base) would take classID as the base -> nil.
            -- Truncate to one value first (local assignment or extra parens).
            local fid = 0
            if C_Item and C_Item.GetItemInfoInstant then
                local t = select(5, C_Item.GetItemInfoInstant(link))
                fid = tonumber(t) or 0
            elseif GetItemInfoInstant then
                local t = select(5, GetItemInfoInstant(link))
                fid = tonumber(t) or 0
            end
            gear[#gear + 1] = string.format(
                '{"slot":"%s","name":"%s","ilvl":%d,"q":%d,"id":%d,"fid":%d}',
                esc(slotName), esc(name), ilvl, q, itemID, fid)
        end
    end

    local name = UnitName("player") or ""
    local realm = GetRealmName() or ""
    return string.format(
        '{"name":"%s","realm":"%s","spec":"%s","spec_icon":%d,"zone":"%s","played":%d,"gear":[%s]}',
        esc(name), esc(realm), esc(spec), specIcon, esc(zone), played, table.concat(gear, ","))
end

-- Bag contents aggregated by itemID: {"items":[{"id":12359,"n":40},...]}.
-- C_Container is the Forever bag API (verified: Baganator/Syndicator use
-- GetContainerNumSlots/GetContainerItemID the same way). Helper path ONLY —
-- too big for the 240-byte relay. Powers the "My bags" auction value view.
local function BuildBagsJSON()
    if not C_Container or not C_Container.GetContainerNumSlots then return "" end
    local counts = {}
    local order = {}
    for bagID = 0, 4 do -- 0 = backpack, 1-4 = bags
        local slots = C_Container.GetContainerNumSlots(bagID)
        for slot = 1, slots do
            local itemID = C_Container.GetContainerItemID(bagID, slot)
            if itemID and itemID > 0 then
                local info = C_Container.GetContainerItemInfo(bagID, slot)
                local n = (info and info.stackCount) or 1
                if not counts[itemID] then
                    counts[itemID] = 0
                    order[#order + 1] = itemID
                end
                counts[itemID] = counts[itemID] + n
            end
        end
    end
    local parts = {}
    for _, id in ipairs(order) do
        parts[#parts + 1] = string.format('{"id":%d,"n":%d}', id, counts[id])
    end
    local name = UnitName("player") or ""
    local realm = GetRealmName() or ""
    return string.format('{"name":"%s","realm":"%s","items":[%s]}',
        (name:gsub('[\\"]', function(c) return "\\" .. c end)),
        (realm:gsub('[\\"]', function(c) return "\\" .. c end)),
        table.concat(parts, ","))
end

-- Quest log for the Quests tab: id, title, level, tag, complete + objectives
-- with progress. C_QuestLog is the Forever namespace — verified by grepping
-- Questie/Leatrix/Plater in the client (GetInfo/GetQuestObjectives/IsComplete
-- all present). Helper path ONLY — too big for the 240-byte relay.
local function BuildQuestJSON()
    if not C_QuestLog or not C_QuestLog.GetNumQuestLogEntries or not C_QuestLog.GetInfo then
        return ""
    end
    local esc = function(s) return (tostring(s):gsub('[\\"]', function(c) return "\\" .. c end)) end
    local parts = {}
    local numEntries = C_QuestLog.GetNumQuestLogEntries()
    for i = 1, numEntries do
        local info = C_QuestLog.GetInfo(i)
        if info and not info.isHeader and type(info.questID) == "number" and info.questID > 0 then
            local qid = info.questID
            local complete = C_QuestLog.IsComplete and C_QuestLog.IsComplete(qid) or false
            local failed = C_QuestLog.IsFailed and C_QuestLog.IsFailed(qid) or false
            local tag = ""
            if C_QuestLog.GetQuestTagInfo then
                local t = C_QuestLog.GetQuestTagInfo(qid)
                if t and type(t.tagName) == "string" then tag = t.tagName end
            end
            -- XP this quest pays at our level: GetQuestLogRewardXP answers for
            -- the SELECTED entry (verified in QuestMaster/Compat.lua), so
            -- select, read, restore. Bare global, guarded.
            local xpReward = 0
            if type(GetQuestLogRewardXP) == "function" and C_QuestLog.SelectQuestLogEntry then
                local prev = 0
                if type(GetQuestLogSelection) == "function" then prev = tonumber(GetQuestLogSelection()) or 0 end
                C_QuestLog.SelectQuestLogEntry(i)
                local ok, xp = pcall(GetQuestLogRewardXP)
                if ok and type(xp) == "number" and xp >= 0 then xpReward = xp end
                if prev > 0 and prev ~= i then C_QuestLog.SelectQuestLogEntry(prev) end
            end
            local objs = {}
            if C_QuestLog.GetQuestObjectives then
                local objectives = C_QuestLog.GetQuestObjectives(qid)
                if type(objectives) == "table" then
                    for _, o in ipairs(objectives) do
                        if type(o) == "table" and o.text and o.text ~= "" then
                            objs[#objs + 1] = string.format(
                                '{"type":"%s","id":%d,"text":"%s","have":%d,"need":%d,"done":%s}',
                                esc(o.type or ""), tonumber(o.id) or 0, esc(o.text),
                                tonumber(o.numFulfilled) or 0, tonumber(o.numNeeded) or 0,
                                (o.finished and "true" or "false"))
                        end
                    end
                end
            end
            parts[#parts + 1] = string.format(
                '{"id":%d,"title":"%s","level":%d,"group":%d,"tag":"%s","complete":%s,"failed":%s,"xp_reward":%d,"objectives":[%s]}',
                qid, esc(info.title or ""), tonumber(info.level) or 0,
                tonumber(info.suggestedGroup) or 0, esc(tag),
                (complete and "true" or "false"), (failed and "true" or "false"),
                xpReward, table.concat(objs, ","))
        end
    end
    local name = UnitName("player") or ""
    local realm = GetRealmName() or ""
    local race = UnitRace("player") or ""
    local class = UnitClass("player") or ""
    -- XP into this level / XP needed for next level (bare globals — verified
    -- in Titan/QuestMaster in the client) for the level-up ETA card.
    local xp = UnitXP and tonumber(UnitXP("player")) or 0
    local xpMax = UnitXPMax and tonumber(UnitXPMax("player")) or 0
    return string.format(
        '{"name":"%s","realm":"%s","level":%d,"race":"%s","class":"%s","xp":%d,"xp_max":%d,"quests":[%s]}',
        esc(name), esc(realm), tonumber(UnitLevel("player")) or 0, esc(race), esc(class),
        xp, xpMax, table.concat(parts, ","))
end

-- Learned recipe spell IDs for the Guides tab ("which recipes do I still
-- need?"). C_TradeSkillUI APIs — verified in the client's own ForeverFishing/
-- MasterChefData.lua: GetProfessionSpells(skillLineID) returns the profession's
-- spell list (MasterChef treats every returned spell as KNOWN), and
-- GetRecipeInfo(id).learned tells us the rest. Helper path ONLY.
local RECIPE_PROFESSIONS = {
    171, -- Alchemy
    164, -- Blacksmithing
    333, -- Enchanting
    202, -- Engineering
    165, -- Leatherworking
    197, -- Tailoring
    185, -- Cooking
    356, -- Fishing
    129, -- First Aid
    186, -- Mining
    182, -- Herbalism
    393, -- Skinning
}

local function BuildRecipesJSON()
    local api = C_TradeSkillUI
    if not api then return "" end
    local known = {}
    local order = {}

    local function add(id)
        if type(id) == "number" and id > 0 and not known[id] then
            known[id] = true
            order[#order + 1] = id
        end
    end

    -- 1. spells the character has trained (profession spell lists)
    if api.GetProfessionSpells then
        for _, skillLineID in ipairs(RECIPE_PROFESSIONS) do
            local ok, spells = pcall(api.GetProfessionSpells, skillLineID)
            if ok and type(spells) == "table" then
                for _, id in ipairs(spells) do add(id) end
            end
        end
    end

    -- 2. recipes marked learned in the recipe cache (covers untrained-but-known)
    if api.GetAllRecipeIDs and api.GetRecipeInfo then
        local ok, ids = pcall(api.GetAllRecipeIDs)
        if ok and type(ids) == "table" then
            for _, id in ipairs(ids) do
                if type(id) == "number" then
                    local ok2, info = pcall(api.GetRecipeInfo, id)
                    if ok2 and type(info) == "table" and info.learned == true then add(id) end
                end
            end
        end
    end

    if #order == 0 then return "" end
    local parts = {}
    for _, id in ipairs(order) do parts[#parts + 1] = tostring(id) end
    local name = UnitName("player") or ""
    local realm = GetRealmName() or ""
    local esc = function(s) return (tostring(s):gsub('[\\"]', function(c) return "\\" .. c end)) end
    return string.format('{"name":"%s","realm":"%s","ids":[%s]}',
        esc(name), esc(realm), table.concat(parts, ","))
end

-- Craft Planner payload: profession skill levels + Legacy talent ranks.
-- The website needs the skill line IDs (not just names) to line the
-- character up with the recipe facts, and the Legacy ranks to fold the
-- perks into the profit maths (Master Chef, Bartering, ...).
--
-- Legacy ranks are read from the generic trait-tree API the same way
-- ForeverCraftAssistant does it: sweep tree IDs, match node names against
-- the known Legacy talent names. Everything is pcall-guarded — when the
-- client hides the trees we simply send no ranks and the website falls
-- back to "no talents".
local LEGACY_TALENTS = {
    { key = "masterChef", name = "Master Chef", max = 5 },
    { key = "meticulous", name = "Meticulous", max = 5 },
    { key = "bartering", name = "Bartering", max = 2 },
    { key = "optimization", name = "Optimization", max = 5 },
    { key = "workingOvertime", name = "Working Overtime", max = 5 },
    { key = "bountifulHarvest", name = "Bountiful Harvest", max = 5 },
    { key = "luremaster", name = "Luremaster", max = 2 },
    { key = "masterForager", name = "Master Forager", max = 5 },
}

local LEGACY_SCAN_MAX_ID = 3000 -- highest trait tree id we bother with
local LEGACY_SCAN_CHUNK = 250  -- trees per frame — never stall the client

local function SafeCall(fn, ...)
    if not fn then return nil end
    local ok, a, b, c = pcall(fn, ...)
    if ok then return a, b, c end
    return nil
end

local function SpellName(id)
    if not id then return nil end
    local ok, name = pcall(C_Spell and C_Spell.GetSpellName or GetSpellInfo, id)
    if ok and type(name) == "string" and name ~= "" then return name end
    return nil
end

-- Scan one trait tree for Legacy talent nodes. Returns key -> rank.
local function ReadLegacyTree(treeID)
    if not C_Traits or not C_Traits.GetConfigIDByTreeID then return nil end
    local configID = SafeCall(C_Traits.GetConfigIDByTreeID, treeID)
    if not configID then return nil end
    local nodeIDs = SafeCall(C_Traits.GetTreeNodes, treeID)
    if type(nodeIDs) ~= "table" then return nil end

    local byName = {}
    for _, t in ipairs(LEGACY_TALENTS) do byName[string.lower(t.name)] = t.key end

    local found, matches = {}, 0
    for _, nodeID in ipairs(nodeIDs) do
        local nodeInfo = SafeCall(C_Traits.GetNodeInfo, configID, nodeID)
        if nodeInfo then
            local activeEntryID = nodeInfo.activeEntry and nodeInfo.activeEntry.entryID
            for _, entryID in ipairs(nodeInfo.entryIDs or {}) do
                local entryInfo = SafeCall(C_Traits.GetEntryInfo, configID, entryID)
                local defID = entryInfo and entryInfo.definitionID
                local def = defID and SafeCall(C_Traits.GetDefinitionInfo, defID)
                if def then
                    local name = def.overrideName
                    if not name or name == "" then name = SpellName(def.spellID) end
                    local key = name and byName[string.lower(name)]
                    if key then
                        local rank = 0
                        if activeEntryID == nil or activeEntryID == entryID then
                            rank = tonumber(nodeInfo.activeRank) or tonumber(nodeInfo.currentRank) or 0
                        end
                        found[key] = rank
                        matches = matches + 1
                    end
                end
            end
        end
    end
    if matches > 0 then return found end
    return nil
end

-- Profession skill lines with their IDs: "171:225,197:100".
local function BuildCraftSkills()
    local parts = {}
    if GetProfessions and GetProfessionInfo then
        local p1, p2, _, fishing, cooking, firstAid = GetProfessions()
        local idxs = {}
        for _, i in ipairs({ p1, p2, cooking, fishing, firstAid }) do
            if i then idxs[#idxs + 1] = i end
        end
        for _, idx in ipairs(idxs) do
            local name, _, skill, _, _, _, skillLineID = GetProfessionInfo(idx)
            if skillLineID and type(name) == "string" and name ~= "" then
                parts[#parts + 1] = string.format("%d:%d", skillLineID, tonumber(skill) or 0)
            end
        end
    end
    return table.concat(parts, ",")
end

local function BuildCraftJSON()
    local name = UnitName("player") or ""
    local realm = GetRealmName() or ""
    local esc = function(s) return (tostring(s):gsub('[\\"]', function(c) return "\\" .. c end)) end

    local ranks = {}
    if C_Traits and C_Traits.GetConfigIDByTreeID then
        local cached = MunkeHubDB and MunkeHubDB.legacyTreeIDs
        if type(cached) == "table" and #cached > 0 then
            for _, treeID in ipairs(cached) do
                local found = ReadLegacyTree(treeID)
                if found then
                    for k, v in pairs(found) do ranks[k] = v end
                end
            end
        else
            -- first run: sweep in chunks so the client never freezes
            local nextID, merged = 1, {}
            local function Step()
                local lastID = math.min(LEGACY_SCAN_MAX_ID, nextID + LEGACY_SCAN_CHUNK - 1)
                for treeID = nextID, lastID do
                    local found = ReadLegacyTree(treeID)
                    if found then
                        for k, v in pairs(found) do ranks[k] = v end
                        merged[#merged + 1] = treeID
                    end
                end
                nextID = lastID + 1
                if nextID <= LEGACY_SCAN_MAX_ID then
                    C_Timer.After(0, Step)
                    return
                end
                if MunkeHubDB and #merged > 0 then MunkeHubDB.legacyTreeIDs = merged end
                MunkeHubDB.craftJSON = BuildCraftJSON()
            end
            C_Timer.After(0, Step)
        end
    end

    local rankParts = {}
    for _, t in ipairs(LEGACY_TALENTS) do
        local r = tonumber(ranks[t.key]) or 0
        if r > 0 then
            if r > t.max then r = t.max end
            rankParts[#rankParts + 1] = string.format('"%s":%d', t.key, r)
        end
    end

    return string.format('{"name":"%s","realm":"%s","skills":"%s","legacy":{%s}}',
        esc(name), esc(realm), BuildCraftSkills(), table.concat(rankParts, ","))
end

local function SyncStats()
    MunkeHubDB.syncJSON = BuildSyncJSON(true)
    MunkeHubDB.detailJSON = BuildDetailJSON()
    MunkeHubDB.bagsJSON = BuildBagsJSON()
    MunkeHubDB.questJSON = BuildQuestJSON()
    MunkeHubDB.recipesJSON = BuildRecipesJSON()
    MunkeHubDB.craftJSON = BuildCraftJSON()
    MunkeHubDB.pvpJSON = BuildPvpJSON()
    MunkeHubDB.pvpKillsJSON = BuildPvpKillsJSON()
    MunkeHubDB.pvpBGJSON = BuildPvpBGJSON()
    if RequestTimePlayed then RequestTimePlayed() end -- fills played via TIME_PLAYED_MSG
    Print("stats saved — the helper uploads them (or /reload to flush now).")
end

-- ---------------------------------------------------------------------------
-- Auction house scan (Gold tab)
--
-- C_AuctionHouse.ReplicateItems() asks the server for the WHOLE auction house
-- in one go. The reply arrives as REPLICATE_ITEM_LIST_UPDATE; then
-- GetNumReplicateItems() + GetReplicateItemInfo(i) walk every listing.
-- The server throttles a full scan to once per 15 minutes — same as
-- Auctionator's full scan, so we keep the same cooldown.
--
-- Result: ahScanJSON in SavedVariables → helper → API, where it becomes the
-- live flip list (minutes old, not the hourly blackwater snapshot).
-- ---------------------------------------------------------------------------
local AH_SCAN_COOLDOWN = 15 * 60 -- seconds between full scans (server rule)
local AH_SCAN_BATCH = 500        -- listings per build step (chunked across frames)
local AH_SCAN_TIMEOUT = 90       -- seconds before we declare the server silent

local function AHIsOpen()
    return MunkeHubDB ~= nil and MunkeHubDB.ahOpen == true
end

-- Heartbeat ticker: while a scan waits for the server we say so out loud,
-- and if the server never answers we fail loudly instead of hanging forever.
local ScanProgress

local function StopScanProgress()
    if ScanProgress then ScanProgress:Cancel(); ScanProgress = nil end
end

-- Build the payload in chunks of AH_SCAN_BATCH listings per frame so a
-- 100k+ listing snapshot never freezes the client. done(listings, payload).
local function BuildAHScanJSONAsync(done)
    local api = C_AuctionHouse
    if not api or not api.ReplicateItems then done(0, "") return end
    local total = api.GetNumReplicateItems and api.GetNumReplicateItems() or 0
    if total <= 0 then done(0, "") return end

    local esc = function(s) return (tostring(s):gsub('[\\"]', function(c) return "\\" .. c end)) end
    local parts, index = {}, 1

    local function Step()
        local last = math.min(index + AH_SCAN_BATCH - 1, total)
        for i = index, last do
            local info = { api.GetReplicateItemInfo(i) }
            -- info[3]=count, info[10]=buyout, info[17]=itemID (Auctionator's
            -- own FullScan uses the same indices on this client)
            local count = tonumber(info[3]) or 0
            local buyout = tonumber(info[10]) or 0
            local itemID = tonumber(info[17]) or 0
            if count > 0 and buyout > 0 and itemID > 0 then
                parts[#parts + 1] = string.format(
                    '{"i":%d,"p":%d,"c":%d}', itemID, math.floor(buyout / count), count)
            end
        end
        index = last + 1
        if index <= total then
            C_Timer.After(0, Step)
            return
        end
        if #parts == 0 then done(0, "") return end
        local name = UnitName("player") or ""
        local realm = GetRealmName() or ""
        done(#parts, string.format('{"name":"%s","realm":"%s","at":%d,"items":[%s]}',
            esc(name), esc(realm), time(), table.concat(parts, ",")))
    end
    Step()
end

local function StartAHScan()
    local api = C_AuctionHouse
    if not api or not api.ReplicateItems then
        Print("|cffff4444this client has no auction house API|r")
        return
    end
    if not AHIsOpen() then
        Print("|cffff4444auction house window is closed|r — open it first, the server only answers while it is open.")
        return
    end
    local last = tonumber(MunkeHubDB and MunkeHubDB.ahScanAt) or 0
    local wait = AH_SCAN_COOLDOWN - (time() - last)
    if wait > 0 then
        Print(string.format("next scan in |cffffffff%d:%02d|r (server allows one every 15 min)",
            math.floor(wait / 60), wait % 60))
        return
    end
    if ScanFrame.inProgress then
        Print(string.format("|cffffffffscan already running|r for %ds — /mh status shows where it is",
            time() - (ScanFrame.startedAt or time())))
        return
    end
    ScanFrame.inProgress = true
    ScanFrame.received = false
    ScanFrame.startedAt = time()
    -- Re-register on EVERY scan. The event fires once per update and the
    -- handler drops it after the first one (the AH fires it when it opens),
    -- so a single registration at load left later scans listening to nothing:
    -- the server answered into the void and /mh scan hung forever.
    ScanFrame:RegisterEvent("REPLICATE_ITEM_LIST_UPDATE")
    api.ReplicateItems()
    Print("|cffffffffscanning the auction house…|r waiting for the server (heartbeat every 20s, gives up after 90s).")

    StopScanProgress()
    local started, nextNudge = time(), 10
    ScanProgress = C_Timer.NewTicker(1, function()
        if not ScanFrame.inProgress then StopScanProgress() return end
        local elapsed = time() - started
        if elapsed >= AH_SCAN_TIMEOUT then
            ScanFrame:CancelScan(string.format(
                "no reply from the server after %ds — close and reopen the auction house, then /mh scan again.",
                elapsed))
            return
        end
        if elapsed >= nextNudge then
            Print(string.format("|cffffffff…scan still running|r %ds%s", elapsed,
                ScanFrame.received and " (server replied, reading listings…)" or " (waiting for the server)"))
            nextNudge = elapsed + 20
        end
    end)
end

-- The scan frame: one hidden frame owns the reply event + the heartbeat.
ScanFrame = CreateFrame("Frame", "MunkeHubScanFrame", UIParent)
ScanFrame.inProgress = false
ScanFrame.received = false
ScanFrame:RegisterEvent("AUCTION_HOUSE_CLOSED")

function ScanFrame:CancelScan(reason)
    self.inProgress = false
    self.received = false
    self:UnregisterEvent("REPLICATE_ITEM_LIST_UPDATE")
    StopScanProgress()
    if reason then Print("|cffff4444" .. reason .. "|r") end
    if ScanWindow and ScanWindow.Refresh then ScanWindow.Refresh() end
end

ScanFrame:SetScript("OnEvent", function(self, event)
    if event == "REPLICATE_ITEM_LIST_UPDATE" then
        if not self.inProgress then
            -- stray update (the AH fires this when it opens): ignore it and
            -- stay armed — this is what used to eat the scan's listener.
            return
        end
        self.received = true
        self:UnregisterEvent("REPLICATE_ITEM_LIST_UPDATE")
        StopScanProgress()
        Print("|cffffffffserver replied|r — reading listings…")
        BuildAHScanJSONAsync(function(n, payload)
            if not self.inProgress then return end -- cancelled while reading
            self.inProgress = false
            self.received = false
            if payload ~= "" then
                MunkeHubDB.ahScanJSON = payload
                MunkeHubDB.ahScanAt = time()
                Print(string.format("|cffffffffscan done: %s listings|r in %ds",
                    n, time() - (self.startedAt or time())))
                Print("SavedVariables only reach disk on |cffffffff/reload|r — type it now and the helper uploads within ~10s.")
            else
                Print("|cffff4444scan came back empty|r — the server sent no listings. Wait a minute, then /mh scan again.")
            end
            if ScanWindow and ScanWindow.Refresh then ScanWindow.Refresh() end
        end)
    elseif event == "AUCTION_HOUSE_CLOSED" then
        if self.inProgress then
            local stage = self.received and " while reading listings" or " before the server replied"
            self:CancelScan("scan cancelled" .. stage .. " (auction house closed)")
        else
            self:UnregisterEvent("REPLICATE_ITEM_LIST_UPDATE")
        end
    end
end)

-- ---------------------------------------------------------------------------
-- Sniper: live prices for WATCHED items only (Gold tab, Option A)
--
-- The full scan (ReplicateItems) is throttled to once per 15 min. Sniping
-- does NOT need it: RequestBrowseResults(item) is the cheap query the
-- default AH UI uses on every open — no 15-min lock. We poll only the items
-- the helper injected into snipeWanted (the website's gold-alerts ids), every
-- SNIPE_POLL seconds while the AH window is open. WoW addons CANNOT do HTTP,
-- so the helper writes snipeWanted into this SavedVariables file while WoW is
-- closed; it applies on the next launch. The helper uploads snipeJSON; the
-- website shows hits + AI appraisal and the player confirms the buy.
-- ---------------------------------------------------------------------------
local SNIPE_POLL = 60             -- seconds between live polls (cheap query)

-- ---------------------------------------------------------------------------
-- Sniper alert toast: when a watched item's live price drops to or under the
-- alert target the website set, flash a toast + play a sound. The target
-- comes from the helper (snipeTargets, copper). One toast per item per
-- SNIPE_ALERT_COOLDOWN so a cheap listing does not spam every poll.
-- ---------------------------------------------------------------------------
local SNIPE_ALERT_COOLDOWN = 300 -- seconds between toasts for the same item
local SnipeAlerted = {}          -- id -> time() of last toast

local SnipeToast = CreateFrame("Frame", "MunkeHubSnipeToast", UIParent)
SnipeToast:SetSize(300, 64)
SnipeToast:SetPoint("TOP", UIParent, "TOP", 0, -140)
SnipeToast:SetFrameStrata("HIGH")
SnipeToast:Hide()

SnipeToast.bg = SnipeToast:CreateTexture(nil, "BACKGROUND")
SnipeToast.bg:SetAllPoints(true)
SnipeToast.bg:SetColorTexture(0.06, 0.05, 0.03, 0.95)

SnipeToast.border = SnipeToast:CreateTexture(nil, "BORDER")
SnipeToast.border:SetPoint("TOPLEFT", 1, -1)
SnipeToast.border:SetPoint("BOTTOMRIGHT", -1, 1)
SnipeToast.border:SetColorTexture(0.78, 0.64, 0.30, 1)

SnipeToast.title = SnipeToast:CreateFontString(nil, "OVERLAY", "GameFontNormal")
SnipeToast.title:SetPoint("TOPLEFT", 12, -10)
SnipeToast.title:SetText("|cffffd100MunkeHub snipe|r")

SnipeToast.text = SnipeToast:CreateFontString(nil, "OVERLAY", "GameFontHighlight")
SnipeToast.text:SetPoint("TOPLEFT", 12, -30)
SnipeToast.text:SetWidth(276)
SnipeToast.text:SetJustifyH("LEFT")
SnipeToast.text:SetText("")

local SnipeToastTimer
local function ShowSnipeToast(msg)
    SnipeToast.text:SetText(msg)
    SnipeToast:Show()
    if SnipeToastTimer then SnipeToastTimer:Cancel() end
    SnipeToastTimer = C_Timer.NewTimer(8, function() SnipeToast:Hide() end)
end

-- Fire a toast if this price meets the alert target (once per cooldown).
local function CheckSnipeAlert(id, price)
    if not (MunkeHubDB and MunkeHubDB.snipeAlerts) then return end
    local targets = MunkeHubDB and MunkeHubDB.snipeTargets
    if type(targets) ~= "table" then return end
    local target = tonumber(targets[id]) or tonumber(targets[tostring(id)])
    if not target or target <= 0 then return end -- watch only, no alert
    if price > target then return end
    local now = time()
    if SnipeAlerted[id] and now - SnipeAlerted[id] < SNIPE_ALERT_COOLDOWN then return end
    SnipeAlerted[id] = now
    local name = ItemName(id) or ("item " .. id)
    ShowSnipeToast(string.format("%s at |cffffffff%s|r (target %s)",
        name, fmtGold(price), fmtGold(target)))
    if PlaySound then pcall(PlaySound, 8959) end -- SOUNDKIT.IG_MAINMENU_OPTION_CHECKBOX_ON
    Print(string.format("|cffffd100snipe!|r %s at %s (target %s)", name, fmtGold(price), fmtGold(target)))
end

local function BuildSnipeJSON()
    local out = {}
    for id, price in pairs(SnipeState or {}) do
        if price and price > 0 then out[#out + 1] = string.format('"%d":%d', id, price) end
    end
    if #out == 0 then return "" end
    return string.format('{"at":%d,"items":{%s}}', time(), table.concat(out, ","))
end

local function StoreSnipe(id, price)
    if not id or not price or price <= 0 then return end
    SnipeState = SnipeState or {}
    SnipeState[id] = price
    if MunkeHubDB then
        MunkeHubDB.snipeJSON = BuildSnipeJSON()
        MunkeHubDB.snipeAt = time()
    end
end

-- The wanted id set the helper injected (empty table = no live poll yet).
local function SnipeWanted()
    local w = MunkeHubDB and MunkeHubDB.snipeWanted
    if type(w) ~= "table" then return nil end
    for id, on in pairs(w) do
        if on and tonumber(id) then return w end
    end
    return nil
end

local SNIPE_PENDING_TTL = 90 -- seconds before an unanswered poll is retried

local function PollSnipe()
    local api = C_AuctionHouse
    if not (api and api.RequestBrowseResults) then return end
    local wanted = SnipeWanted()
    if not wanted then return end
    SnipePending = SnipePending or {}
    local now = time()
    for id in pairs(wanted) do
        id = tonumber(id)
        -- An item with NO auctions never comes back in the results, so a
        -- permanent pending flag would silence it forever. Expire instead.
        local sentAt = id and SnipePending[id]
        if id and (not sentAt or now - sentAt > SNIPE_PENDING_TTL) then
            SnipePending[id] = now
            local item = (Item and Item.CreateFromItemID) and Item:CreateFromItemID(id) or nil
            if item and item.ContinueOnItemLoad then
                item:ContinueOnItemLoad(function()
                    if C_AuctionHouse and C_AuctionHouse.RequestBrowseResults then
                        C_AuctionHouse.RequestBrowseResults(item)
                    end
                end)
            end
        end
    end
end

local function OnSnipeResults()
    local api = C_AuctionHouse
    if not (api and api.GetBrowseResults) then return end
    local results = api.GetBrowseResults()
    if type(results) ~= "table" then return end
    for _, r in ipairs(results) do
        local id = r.itemID
        local buyout = r.buyoutAmount or 0
        if id and buyout and buyout > 0 then
            StoreSnipe(id, buyout)
            CheckSnipeAlert(id, buyout)
        end
        if SnipePending then SnipePending[id] = nil end
    end
end

-- ---------------------------------------------------------------------------
-- Guild relay: broadcast our stats, collect everyone else's
-- ---------------------------------------------------------------------------
local function BroadcastStats()
    if not C_ChatInfo or not IsInGuild() then return end
    -- full payload first (professions + gold), fall back to the plain one
    -- if the message would exceed the WoW addon limit
    local msg = BuildSyncJSON(true)
    if #msg + #PREFIX > 240 then msg = BuildSyncJSON(false) end
    if #msg + #PREFIX > 240 then return end -- WoW addon message limit
    C_ChatInfo.SendAddonMessage(PREFIX, msg, "GUILD")
end

local function RebuildRelayJSON()
    local map = MunkeHubDB.relayMap
    if not map then
        MunkeHubDB.relayJSON = ""
        return
    end
    local parts = {}
    for _, v in pairs(map) do
        parts[#parts + 1] = v
    end
    MunkeHubDB.relayJSON = (#parts > 0) and ("[" .. table.concat(parts, ",") .. "]") or ""
end

local function ReceiveRelay(prefix, message)
    if prefix ~= PREFIX then return end
    -- keyed by character name (owner grouping removed in v0.8.0)
    local key = message:match('"name":"([^"]*)"')
    if not key or key == "" then return end

    MunkeHubDB.relayMap = MunkeHubDB.relayMap or {}
    MunkeHubDB.relayMap[key] = message

    -- cap the map (drop one arbitrary entry when over)
    local count = 0
    for _ in pairs(MunkeHubDB.relayMap) do count = count + 1 end
    if count > RELAY_MAX then
        for k in pairs(MunkeHubDB.relayMap) do
            MunkeHubDB.relayMap[k] = nil
            break
        end
    end
    RebuildRelayJSON()
    -- keep the roster window live while it is open
    if RosterWindow and RosterWindow:IsShown() then RosterWindow.Refresh() end
end

-- ---------------------------------------------------------------------------
-- Auction house window (Gold tab in game)
--
-- A small window that shows the last scan + a Refresh button. It is NOT a
-- replacement for the default AH UI — it is the MunkeHub scan console:
--   • Refresh  → full AH scan for the website (15 min server cooldown)
--   • Status   → listings cached, last scan age, cooldown left
-- Opened with /mh ah or the minimap-less button in the AH frame.
-- ---------------------------------------------------------------------------
ScanWindow = CreateFrame("Frame", "MunkeHubScanWindow", UIParent)
ScanWindow:SetSize(320, 190)
ScanWindow:SetPoint("CENTER")
ScanWindow:SetFrameStrata("DIALOG")
ScanWindow:Hide()
ScanWindow:SetMovable(true)
ScanWindow:EnableMouse(true)
ScanWindow:RegisterForDrag("LeftButton")
ScanWindow:SetScript("OnDragStart", ScanWindow.StartMoving)
ScanWindow:SetScript("OnDragStop", ScanWindow.StopMovingOrSizing)

ScanWindow.bg = ScanWindow:CreateTexture(nil, "BACKGROUND")
ScanWindow.bg:SetAllPoints(true)
ScanWindow.bg:SetColorTexture(0.05, 0.05, 0.07, 0.95)

ScanWindow.border = ScanWindow:CreateTexture(nil, "BORDER")
ScanWindow.border:SetPoint("TOPLEFT", 1, -1)
ScanWindow.border:SetPoint("BOTTOMRIGHT", -1, 1)
ScanWindow.border:SetColorTexture(0.78, 0.64, 0.30, 1)

ScanWindow.title = ScanWindow:CreateFontString(nil, "OVERLAY", "GameFontNormal")
ScanWindow.title:SetPoint("TOP", 0, -12)
ScanWindow.title:SetText("MunkeHub · Auction House")

ScanWindow.status = ScanWindow:CreateFontString(nil, "OVERLAY", "GameFontHighlight")
ScanWindow.status:SetPoint("TOP", 0, -38)
ScanWindow.status:SetWidth(290)
ScanWindow.status:SetJustifyH("CENTER")
ScanWindow.status:SetText("")

ScanWindow.hint = ScanWindow:CreateFontString(nil, "OVERLAY", "GameFontDisable")
ScanWindow.hint:SetPoint("TOP", 0, -96)
ScanWindow.hint:SetWidth(290)
ScanWindow.hint:SetJustifyH("CENTER")
ScanWindow.hint:SetText("One full scan every 15 minutes (server rule).\nThe website's Gold tab reads the result.")

ScanWindow.refresh = CreateFrame("Button", nil, ScanWindow, "UIPanelButtonTemplate")
ScanWindow.refresh:SetSize(150, 28)
ScanWindow.refresh:SetPoint("BOTTOM", 0, 16)
ScanWindow.refresh:SetText("Refresh auction house")
ScanWindow.refresh:SetScript("OnClick", function()
    StartAHScan()
    ScanWindow.Refresh()
end)

ScanWindow.close = CreateFrame("Button", nil, ScanWindow, "UIPanelCloseButton")
ScanWindow.close:SetPoint("TOPRIGHT", 4, 4)

function ScanWindow.Refresh()
    local last = tonumber(MunkeHubDB and MunkeHubDB.ahScanAt) or 0
    local n = 0
    if MunkeHubDB and MunkeHubDB.ahScanJSON ~= "" then
        for _ in gmatch(MunkeHubDB.ahScanJSON, '"i":') do n = n + 1 end
    end
    local lines = {}
    if n > 0 then
        local age = math.max(0, time() - last)
        lines[#lines + 1] = string.format("|cffffffff%d|r listings cached", n)
        if age < 60 then
            lines[#lines + 1] = string.format("last scan: |cffffffff%d sec ago|r", age)
        else
            lines[#lines + 1] = string.format("last scan: |cffffffff%d min ago|r", math.floor(age / 60))
        end
    else
        lines[#lines + 1] = "|cffff4444no scan yet|r"
    end
    local wait = AH_SCAN_COOLDOWN - (time() - last)
    if n > 0 and wait > 0 then
        lines[#lines + 1] = string.format("next scan in |cffffffff%d:%02d|r",
            math.floor(wait / 60), wait % 60)
        ScanWindow.refresh:Disable()
    else
        lines[#lines + 1] = "|cffffffffready to scan|r"
        ScanWindow.refresh:Enable()
    end
    ScanWindow.status:SetText(table.concat(lines, "\n"))
end

-- Keep the window's numbers fresh while it is open.
C_Timer.NewTicker(1, function()
    if ScanWindow and ScanWindow.IsShown and ScanWindow:IsShown() then ScanWindow.Refresh() end
end)

-- ---------------------------------------------------------------------------
-- Guild roster window (/mh roster)
--
-- The addon already receives every guild member's stats through the relay
-- (CHAT_MSG_ADDON -> relayMap -> relayJSON). Until now nothing showed them
-- in game. This window parses relayJSON and lists the guild, sortable by
-- clicking a column header.
-- ---------------------------------------------------------------------------
local ROW_H = 22

-- Parse one relay entry (a flat JSON object) into a table.
-- NOTE: a naive gmatch on [^,}]+ breaks on values that contain commas
-- ("professions":"Tailoring,Enchanting"), so scan properly: quoted strings
-- are read to their closing quote (honouring escapes), bare values to , or }.
local function ParseRelayEntry(s)
    local t = {}
    local i, n = 1, #s
    while i <= n do
        local _, ke, key = s:find('"([%w_]+)"%s*:%s*', i)
        if not ke then break end
        i = ke + 1
        if s:sub(i, i) == '"' then
            local j, buf = i + 1, {}
            while j <= n do
                local ch = s:sub(j, j)
                if ch == "\\" then
                    buf[#buf + 1] = s:sub(j + 1, j + 1)
                    j = j + 2
                elseif ch == '"' then
                    break
                else
                    buf[#buf + 1] = ch
                    j = j + 1
                end
            end
            t[key] = table.concat(buf)
            i = j + 1
        else
            local j = i
            while j <= n and not s:find("[,}]", j) do j = j + 1 end
            local raw = s:sub(i, j - 1):gsub("%s+$", "")
            t[key] = tonumber(raw) or raw
            i = j
        end
    end
    return t
end

local function RosterEntries()
    local out = {}
    local relay = MunkeHubDB and MunkeHubDB.relayJSON or ""
    for obj in relay:gmatch("({.-})") do
        local e = ParseRelayEntry(obj)
        if type(e.name) == "string" and e.name ~= "" then out[#out + 1] = e end
    end
    return out
end

local RosterSort = { key = "level", desc = true }

local function SortRoster(list)
    local key, desc = RosterSort.key, RosterSort.desc
    table.sort(list, function(a, b)
        local av, bv = a[key], b[key]
        if key == "name" or key == "class" or key == "professions" then
            av, bv = tostring(av or ""):lower(), tostring(bv or ""):lower()
            if av == bv then return tostring(a.name or "") < tostring(b.name or "") end
            if desc then return av > bv end
            return av < bv
        end
        av, bv = tonumber(av) or 0, tonumber(bv) or 0
        if av == bv then return tostring(a.name or "") < tostring(b.name or "") end
        if desc then return av > bv end
        return av < bv
    end)
end

RosterWindow = CreateFrame("Frame", "MunkeHubRosterWindow", UIParent)
RosterWindow:SetSize(620, 440)
RosterWindow:SetPoint("CENTER")
RosterWindow:SetFrameStrata("DIALOG")
RosterWindow:Hide()
RosterWindow:SetMovable(true)
RosterWindow:EnableMouse(true)
RosterWindow:RegisterForDrag("LeftButton")
RosterWindow:SetScript("OnDragStart", RosterWindow.StartMoving)
RosterWindow:SetScript("OnDragStop", RosterWindow.StopMovingOrSizing)
RosterWindow:SetClampedToScreen(true)

RosterWindow.bg = RosterWindow:CreateTexture(nil, "BACKGROUND")
RosterWindow.bg:SetAllPoints(true)
RosterWindow.bg:SetColorTexture(0.05, 0.05, 0.07, 0.96)

RosterWindow.border = RosterWindow:CreateTexture(nil, "BORDER")
RosterWindow.border:SetPoint("TOPLEFT", 1, -1)
RosterWindow.border:SetPoint("BOTTOMRIGHT", -1, 1)
RosterWindow.border:SetColorTexture(0.78, 0.64, 0.30, 1)

RosterWindow.title = RosterWindow:CreateFontString(nil, "OVERLAY", "GameFontNormal")
RosterWindow.title:SetPoint("TOP", 0, -12)
RosterWindow.title:SetText("MunkeHub · Guild roster")

RosterWindow.count = RosterWindow:CreateFontString(nil, "OVERLAY", "GameFontDisable")
RosterWindow.count:SetPoint("TOP", 0, -30)
RosterWindow.count:SetText("")

RosterWindow.close = CreateFrame("Button", nil, RosterWindow, "UIPanelCloseButton")
RosterWindow.close:SetPoint("TOPRIGHT", 4, 4)

RosterWindow.scroll = CreateFrame("ScrollFrame", "MunkeHubRosterScroll", RosterWindow, "UIPanelScrollFrameTemplate")
RosterWindow.scroll:SetPoint("TOPLEFT", 8, -58)
RosterWindow.scroll:SetPoint("BOTTOMRIGHT", -28, 12)
RosterWindow.content = CreateFrame("Frame", nil, RosterWindow.scroll)
RosterWindow.content:SetSize(584, 1)
RosterWindow.scroll:SetScrollChild(RosterWindow.content)

-- Column layout: { key, label, x, width } — must fit inside 584px
local ROSTER_COLS = {
    { key = "name", label = "Name", x = 4, w = 150 },
    { key = "level", label = "Lvl", x = 158, w = 36 },
    { key = "class", label = "Class", x = 198, w = 110 },
    { key = "professions", label = "Professions", x = 312, w = 140 },
    { key = "gold", label = "Gold", x = 456, w = 66 },
    { key = "ilvl", label = "iLvl", x = 526, w = 40 },
}

-- Header: one clickable button per column.
for _, col in ipairs(ROSTER_COLS) do
    local b = CreateFrame("Button", nil, RosterWindow)
    b:SetSize(col.w, 18)
    b:SetPoint("TOPLEFT", RosterWindow, "TOPLEFT", col.x, -40)
    b.label = b:CreateFontString(nil, "OVERLAY", "GameFontNormalSmall")
    b.label:SetAllPoints(true)
    b.label:SetJustifyH("LEFT")
    b.label:SetText(col.label)
    b:SetScript("OnClick", function()
        if RosterSort.key == col.key then
            RosterSort.desc = not RosterSort.desc
        else
            RosterSort.key = col.key
            RosterSort.desc = (col.key ~= "name" and col.key ~= "class" and col.key ~= "professions")
        end
        RosterWindow.Refresh()
    end)
    b:SetScript("OnEnter", function(self)
        self.label:SetTextColor(1, 0.82, 0)
    end)
    b:SetScript("OnLeave", function(self)
        self.label:SetTextColor(1, 1, 1)
    end)
end

local RosterRows = {}

local function GetRosterRow(i)
    local row = RosterRows[i]
    if row then return row end
    row = CreateFrame("Frame", nil, RosterWindow.content)
    row:SetSize(584, ROW_H)
    row.bg = row:CreateTexture(nil, "BACKGROUND")
    row.bg:SetAllPoints(true)
    row.bg:SetColorTexture(1, 1, 1, 0.03)
    row.cells = {}
    for _, col in ipairs(ROSTER_COLS) do
        local fs = row:CreateFontString(nil, "OVERLAY", "GameFontHighlightSmall")
        fs:SetPoint("LEFT", col.x, 0)
        fs:SetWidth(col.w)
        fs:SetJustifyH("LEFT")
        row.cells[col.key] = fs
    end
    RosterRows[i] = row
    return row
end

function RosterWindow.Refresh()
    local list = RosterEntries()
    SortRoster(list)
    RosterWindow.count:SetText(#list .. " guild members relayed" ..
        (RosterSort.key ~= "name" and (" · sorted by " .. RosterSort.key) or ""))
    for i = 1, #list do
        local e = list[i]
        local row = GetRosterRow(i)
        row:ClearAllPoints()
        row:SetPoint("TOPLEFT", 0, -(i - 1) * ROW_H)
        local display = tostring(e.name or "")
        if type(e.last_name) == "string" and e.last_name ~= "" then
            display = display .. " " .. e.last_name
        end
        row.cells.name:SetText(display)
        row.cells.level:SetText(tostring(tonumber(e.level) or 0))
        row.cells.class:SetText(tostring(e.class or ""))
        row.cells.professions:SetText(tostring(e.professions or ""))
        row.cells.gold:SetText(e.gold and fmtGold(e.gold) or "-")
        row.cells.ilvl:SetText(string.format("%.1f", tonumber(e.ilvl) or 0))
        row:Show()
    end
    for i = #list + 1, #RosterRows do RosterRows[i]:Hide() end
    RosterWindow.content:SetHeight(math.max(1, #list * ROW_H))
end

-- ---------------------------------------------------------------------------
-- Minimap button: left-click = roster, right-click = AH scan window.
-- Drag it around the minimap ring; the angle is saved.
-- ---------------------------------------------------------------------------
MiniBtn = CreateFrame("Button", "MunkeHubMinimapButton", Minimap)
MiniBtn:SetSize(32, 32)
MiniBtn:SetFrameStrata("MEDIUM")
MiniBtn:SetFrameLevel(8)
MiniBtn:RegisterForClicks("LeftButtonUp", "RightButtonUp")
MiniBtn:RegisterForDrag("LeftButton")
MiniBtn:SetMovable(true)
MiniBtn:SetClampedToScreen(true)

MiniBtn.icon = MiniBtn:CreateTexture(nil, "BACKGROUND")
MiniBtn.icon:SetSize(20, 20)
MiniBtn.icon:SetPoint("CENTER", 0, 0)
MiniBtn.icon:SetTexture("Interface\\Icons\\INV_Misc_Coin_01")
MiniBtn.icon:SetTexCoord(0.08, 0.92, 0.08, 0.92)

MiniBtn.border = MiniBtn:CreateTexture(nil, "OVERLAY")
MiniBtn.border:SetSize(54, 54)
MiniBtn.border:SetPoint("CENTER", 0, 0)
MiniBtn.border:SetTexture("Interface\\Minimap\\MiniMap-TrackingBorder")

local function UpdateMinimapPos()
    if not (MiniBtn and Minimap) then return end
    local angle = math.rad(tonumber(MunkeHubDB and MunkeHubDB.minimapAngle) or 220)
    local x = math.cos(angle) * 80
    local y = math.sin(angle) * 80
    MiniBtn:ClearAllPoints()
    MiniBtn:SetPoint("CENTER", Minimap, "CENTER", x, y)
end

MiniBtn:SetScript("OnDragStart", function(self)
    self:SetScript("OnUpdate", function(self)
        local mx, my = Minimap:GetCenter()
        local cx, cy = GetCursorPosition()
        local scale = Minimap:GetEffectiveScale()
        cx, cy = cx / scale, cy / scale
        local angle = math.deg(math.atan2(cy - my, cx - mx))
        if MunkeHubDB then MunkeHubDB.minimapAngle = angle end
        UpdateMinimapPos()
    end)
end)
MiniBtn:SetScript("OnDragStop", function(self)
    self:SetScript("OnUpdate", nil)
end)
MiniBtn:SetScript("OnClick", function(self, button)
    if button == "RightButton" then
        ScanWindow:Show()
        ScanWindow.Refresh()
    else
        RosterWindow:Show()
        RosterWindow.Refresh()
    end
end)
MiniBtn:SetScript("OnEnter", function(self)
    GameTooltip:SetOwner(self, "ANCHOR_LEFT")
    GameTooltip:AddLine("MunkeHub")
    GameTooltip:AddLine("Left-click: guild roster", 1, 1, 1)
    GameTooltip:AddLine("Right-click: auction house scan", 1, 1, 1)
    GameTooltip:AddLine("Drag: move around the minimap", 0.7, 0.7, 0.7)
    GameTooltip:Show()
end)
MiniBtn:SetScript("OnLeave", function() GameTooltip:Hide() end)

-- ---------------------------------------------------------------------------
-- PvP: honor, HK, kill feed, battlegrounds, zone heatmap
--
-- Munkeklubben is a PVP guild, so the site gets a PvP page. Everything here
-- is read from APIs verified in the installed addons:
--   honor balance      C_CurrencyInfo.GetCurrencyInfo(1792)   (Headhunter)
--   lifetime HK + rank GetPVPLifetimeStats("player")          (Spy)
--   session HK + honor GetPVPSessionStats()                   (Headhunter)
--   yesterday          GetPVPYesterdayStats()
--   rank name          GetPVPRankInfo(rank, unit)             (Leatrix)
--   BG scoreboard      C_PvP.GetScoreInfo(i)                  (Plater)
--   BG winner          GetBattlefieldWinner()                 (DBM)
--
-- KILL FEED: COMBAT_LOG_EVENT_UNFILTERED is blocked for addons on this
-- client (Headhunter says so), so we parse the combat log CHAT TAB text —
-- the same trick Headhunter uses. Scope is "kills I witnessed", which is
-- exactly what a guild page wants.
--
-- NOTE: Classic PvP rank TITLES (UnitPVPRank) do not exist on Forever
-- (Spy\Forever.lua). GetPVPRankInfo still answers, so we show that.
-- ---------------------------------------------------------------------------
local HONOR_CURRENCY = 1792
local PVP_KILL_MAX = 60   -- rolling kill buffer kept in SavedVariables
local PVP_BG_MAX = 30     -- rolling battleground buffer

local PvpBGActive = false -- are we inside a battleground right now?
local PvpBGStartKB = 0
local PvpBGStartDeaths = 0

-- honor balance (nil when the currency API is missing)
local function ReadHonor()
    if not (C_CurrencyInfo and C_CurrencyInfo.GetCurrencyInfo) then return nil end
    local ok, info = pcall(C_CurrencyInfo.GetCurrencyInfo, HONOR_CURRENCY)
    if ok and info and type(info.quantity) == "number" then return info.quantity end
    return nil
end

-- lifetime HK + highest rank (rank 0 when the API is missing)
local function ReadLifetime()
    if not GetPVPLifetimeStats then return 0, 0 end
    local ok, hk, _, rank = pcall(GetPVPLifetimeStats, "player")
    if not ok then return 0, 0 end
    return tonumber(hk) or 0, tonumber(rank) or 0
end

-- session HK + honor earned this login
local function ReadSession()
    if not GetPVPSessionStats then return 0, 0 end
    local ok, hk, honor = pcall(GetPVPSessionStats)
    if not ok then return 0, 0 end
    return tonumber(hk) or 0, tonumber(honor) or 0
end

-- rank name for a rank index ("Sergeant", "Knight-Lieutenant", ...)
local function ReadRankName(rank)
    if not rank or rank <= 0 or not GetPVPRankInfo then return "" end
    local ok, name = pcall(GetPVPRankInfo, rank, "player")
    if ok and type(name) == "string" then return name end
    return ""
end

-- strip chat colour/link codes so a kill line reads as plain text
local function StripChatCodes(text)
    text = text:gsub("|H.-|h(.-)|h", "%1")
    text = text:gsub("|c%x%x%x%x%x%x%x%x", ""):gsub("|r", "")
    text = text:gsub("|T.-|t", ""):gsub("|A.-|a", "")
    return text
end

-- is this GUID/name me (or my pet)?
local function IsMe(guid, name)
    local me = UnitGUID("player")
    if guid and me then return guid == me end
    local myName = UnitName("player")
    return name ~= nil and myName ~= nil and name == myName
end

-- record one witnessed kill or death into the rolling buffers
local function RecordPvpKill(killer, victim, iDied)
    if not MunkeHubDB then return end
    if not killer or killer == "" or not victim or victim == "" then return end
    local zone = GetZoneText() or ""
    local t = time()
    local list = MunkeHubDB.pvpKills
    if type(list) ~= "table" then list = {}; MunkeHubDB.pvpKills = list end
    -- dedupe: the same pair within 5s is the same kill (chat + scoreboard)
    for i = #list, 1, -1 do
        local e = list[i]
        if e.k == killer and e.v == victim and math.abs((tonumber(e.t) or 0) - t) <= 5 then
            return
        end
    end
    list[#list + 1] = { k = killer, v = victim, z = zone, t = t, d = iDied and 1 or 0 }
    while #list > PVP_KILL_MAX do table.remove(list, 1) end

    -- zone heatmap: kills I made vs deaths I suffered
    local zones = MunkeHubDB.pvpZones
    if type(zones) ~= "table" then zones = {}; MunkeHubDB.pvpZones = zones end
    local z = zones[zone]
    if type(z) ~= "table" then z = { 0, 0 }; zones[zone] = z end
    if iDied then z[2] = (tonumber(z[2]) or 0) + 1 else z[1] = (tonumber(z[1]) or 0) + 1 end
end

-- parse one combat-log chat line for a PARTY_KILL
local function OnCombatLogText(text)
    if type(text) ~= "string" or not MunkeHubDB then return end
    -- fast reject: a kill line always carries the PARTY_KILL action or the
    -- localised kill word, and at least two unit links
    local hasKill = text:find("PARTY_KILL", 1, true)
    if not hasKill then
        local word = type(ACTION_PARTY_KILL) == "string" and ACTION_PARTY_KILL or nil
        if not (word and word ~= "" and text:find(word, 1, true)) then return end
    end
    local units = {}
    for guid, name in text:gmatch("|Hunit:([^:|]+):([^|]*)|h") do
        units[#units + 1] = { guid = guid, name = name ~= "" and name or nil }
    end
    if #units < 2 then return end
    local src, dst = units[1], units[2]
    -- victim must be a player (NPC kills are not PvP)
    if not (dst.guid and dst.guid:find("^Player%-")) then return end
    local srcName = src.name or ""
    local dstName = dst.name or ""
    if IsMe(src.guid, srcName) and not IsMe(dst.guid, dstName) then
        RecordPvpKill(UnitName("player") or srcName, dstName, false)
    elseif IsMe(dst.guid, dstName) and not IsMe(src.guid, srcName) then
        RecordPvpKill(srcName, UnitName("player") or dstName, true)
    end
end

-- hook every chat frame's AddMessage once (the combat log is a chat frame)
local pvpLogHooked = false
local function HookCombatLog()
    if pvpLogHooked then return end
    pvpLogHooked = true
    local function hookFrame(frame)
        if type(frame) ~= "table" or type(frame.AddMessage) ~= "function" then return end
        pcall(hooksecurefunc, frame, "AddMessage", function(_, text) OnCombatLogText(text) end)
    end
    -- the shared widget method sees every chat frame at once
    if ChatFrame1 then
        local mt = getmetatable(ChatFrame1)
        local methods = mt and mt.__index
        if type(methods) == "table" and type(methods.AddMessage) == "function" then
            pcall(hooksecurefunc, methods, "AddMessage", function(_, text) OnCombatLogText(text) end)
        end
    end
    hookFrame(_G.COMBATLOG)
    for i = 1, (NUM_CHAT_WINDOWS or 10) do
        local cf = _G["ChatFrame" .. i]
        if cf and cf ~= _G.COMBATLOG then hookFrame(cf) end
    end
end

-- read my own row from the battleground scoreboard
local function ReadMyScore()
    if not (C_PvP and C_PvP.GetScoreInfo) then return nil end
    local n = GetNumBattlefieldScores and GetNumBattlefieldScores() or 0
    local me = UnitName("player")
    for i = 1, n do
        local ok, s = pcall(C_PvP.GetScoreInfo, i)
        if ok and s and s.name then
            local base = s.name:match("^([^-]+)")
            if base == me then
                return {
                    kb = tonumber(s.killingBlows) or 0,
                    deaths = tonumber(s.deaths) or 0,
                }
            end
        end
    end
    return nil
end

-- are we inside a battleground?
local function InBattleground()
    local inInstance, itype = IsInInstance()
    return inInstance and itype == "pvp"
end

-- record a finished battleground (called when we leave the instance)
local function FinishBattleground()
    if not PvpBGActive or not MunkeHubDB then return end
    PvpBGActive = false
    local score = ReadMyScore()
    local kb = score and score.kb or 0
    local deaths = score and score.deaths or 0
    -- winner: 1 = Horde, 2 = Alliance (0 = no winner recorded)
    local winner = GetBattlefieldWinner and GetBattlefieldWinner() or 0
    local faction = UnitFactionGroup("player")
    local result = "loss"
    if (winner == 1 and faction == "Horde") or (winner == 2 and faction == "Alliance") then
        result = "win"
    end
    local map = GetRealZoneText() or GetZoneText() or "Battleground"
    local t = time()
    local bgs = MunkeHubDB.pvpBGs
    if type(bgs) ~= "table" then bgs = {}; MunkeHubDB.pvpBGs = bgs end
    bgs[#bgs + 1] = { map = map, result = result, kb = kb, deaths = deaths, t = t }
    while #bgs > PVP_BG_MAX do table.remove(bgs, 1) end

    -- lifetime counters
    local bg = MunkeHubDB.pvpBG
    if type(bg) ~= "table" then bg = { wins = 0, losses = 0, kb = 0, deaths = 0 }; MunkeHubDB.pvpBG = bg end
    if result == "win" then bg.wins = (tonumber(bg.wins) or 0) + 1
    else bg.losses = (tonumber(bg.losses) or 0) + 1 end
    bg.kb = (tonumber(bg.kb) or 0) + kb
    bg.deaths = (tonumber(bg.deaths) or 0) + deaths

    Print(string.format("battleground %s: |cffffffff%s|r (%d KB, %d deaths)",
        result == "win" and "|cff00ff96WIN|r" or "|cffff4444LOSS|r", map, kb, deaths))
end

-- build the own-stats payload
function BuildPvpJSON()
    local esc = function(s) return (tostring(s):gsub('[\\"]', function(c) return "\\" .. c end)) end
    local name = UnitName("player") or ""
    local realm = GetRealmName() or ""

    local honor = ReadHonor() or 0
    local hk, rank = ReadLifetime()
    local hkSession, honorSession = ReadSession()
    local rankName = ReadRankName(rank)

    -- honor earned today: baseline the balance at the first sync of the day
    local today = date("%Y-%m-%d")
    if MunkeHubDB.pvpDay ~= today then
        MunkeHubDB.pvpDay = today
        MunkeHubDB.pvpDayBase = honor
    end
    local honorToday = honor - (tonumber(MunkeHubDB.pvpDayBase) or honor)
    if honorToday < 0 then honorToday = 0 end

    local bg = MunkeHubDB.pvpBG or {}
    local zones = MunkeHubDB.pvpZones or {}
    local zoneParts = {}
    for zone, v in pairs(zones) do
        if type(v) == "table" then
            zoneParts[#zoneParts + 1] = string.format('"%s":[%d,%d]',
                esc(zone), tonumber(v[1]) or 0, tonumber(v[2]) or 0)
        end
    end

    return string.format(
        '{"name":"%s","realm":"%s","honor":%d,"honor_today":%d,"honor_session":%d,' ..
        '"hk":%d,"hk_session":%d,"rank":%d,"rank_name":"%s",' ..
        '"bg_wins":%d,"bg_losses":%d,"kb":%d,"deaths":%d,"zones":{%s}}',
        esc(name), esc(realm), honor, honorToday, honorSession,
        hk, hkSession, rank, esc(rankName),
        tonumber(bg.wins) or 0, tonumber(bg.losses) or 0,
        tonumber(bg.kb) or 0, tonumber(bg.deaths) or 0,
        table.concat(zoneParts, ","))
end

-- build the kill-feed payload (the API dedupes, so re-sending is safe)
function BuildPvpKillsJSON()
    local esc = function(s) return (tostring(s):gsub('[\\"]', function(c) return "\\" .. c end)) end
    local list = MunkeHubDB.pvpKills
    if type(list) ~= "table" or #list == 0 then return "" end
    local parts = {}
    for _, e in ipairs(list) do
        parts[#parts + 1] = string.format('{"k":"%s","v":"%s","z":"%s","t":%d,"d":%s}',
            esc(e.k or ""), esc(e.v or ""), esc(e.z or ""),
            tonumber(e.t) or 0, (tonumber(e.d) == 1) and "true" or "false")
    end
    local name = UnitName("player") or ""
    local realm = GetRealmName() or ""
    return string.format('{"name":"%s","realm":"%s","kills":[%s]}',
        esc(name), esc(realm), table.concat(parts, ","))
end

-- build the battleground payload
function BuildPvpBGJSON()
    local esc = function(s) return (tostring(s):gsub('[\\"]', function(c) return "\\" .. c end)) end
    local list = MunkeHubDB.pvpBGs
    if type(list) ~= "table" or #list == 0 then return "" end
    local parts = {}
    for _, e in ipairs(list) do
        parts[#parts + 1] = string.format('{"map":"%s","result":"%s","kb":%d,"deaths":%d,"t":%d}',
            esc(e.map or ""), esc(e.result or "loss"),
            tonumber(e.kb) or 0, tonumber(e.deaths) or 0, tonumber(e.t) or 0)
    end
    local name = UnitName("player") or ""
    local realm = GetRealmName() or ""
    return string.format('{"name":"%s","realm":"%s","bgs":[%s]}',
        esc(name), esc(realm), table.concat(parts, ","))
end

-- ---------------------------------------------------------------------------
-- Live flush: write SavedVariables to disk WITHOUT a /reload
--
-- SavedVariables normally only hit disk on /reload or logout, which made the
-- website lag by minutes. This client exposes SaveAddOnVariables (verified in
-- RPHelper, which uses it for exactly this), so we can flush on demand and the
-- helper picks the change up within one poll interval.
--
-- Everything is pcall-guarded and probed once: if the API is missing or
-- silently fails, we fall back to the old behaviour (flush on /reload only)
-- and say so in /mh status.
-- ---------------------------------------------------------------------------
local LIVE_FLUSH_INTERVAL = 30 -- seconds between automatic flushes
local flushApiWorks = nil      -- nil = not probed yet, true/false = result
local lastFlushAt = 0
local flushCount = 0

local function FlushSavedVariables()
    if flushApiWorks == false then return false end
    local ok = pcall(function()
        if SaveAddOnVariables then
            SaveAddOnVariables(ADDON_NAME)
        elseif C_AddOns and C_AddOns.SaveAddOnVariables then
            C_AddOns.SaveAddOnVariables(ADDON_NAME)
        else
            error("SaveAddOnVariables not available")
        end
    end)
    if ok then
        flushApiWorks = true
        lastFlushAt = time()
        flushCount = flushCount + 1
        if MunkeHubDB then MunkeHubDB.flushCount = flushCount end
    else
        flushApiWorks = false
    end
    return ok
end

-- Rebuild every payload, then flush. Cheap enough to run every 30s: the
-- builders are pure string assembly over already-cached game data.
local function RefreshAndFlush()
    if not MunkeHubDB then return end
    if MunkeHubDB.liveFlush == false then return end
    MunkeHubDB.syncJSON = BuildSyncJSON(true)
    MunkeHubDB.detailJSON = BuildDetailJSON()
    MunkeHubDB.bagsJSON = BuildBagsJSON()
    MunkeHubDB.questJSON = BuildQuestJSON()
    MunkeHubDB.craftJSON = BuildCraftJSON()
    -- PvP: cheap string assembly, refresh every flush
    MunkeHubDB.pvpJSON = BuildPvpJSON()
    MunkeHubDB.pvpKillsJSON = BuildPvpKillsJSON()
    MunkeHubDB.pvpBGJSON = BuildPvpBGJSON()
    -- recipesJSON is expensive (walks the whole recipe cache) — refresh it
    -- only every 5th flush (~2.5 min) instead of every tick.
    if flushCount % 5 == 0 then
        MunkeHubDB.recipesJSON = BuildRecipesJSON()
    end
    FlushSavedVariables()
end

-- ---------------------------------------------------------------------------
-- Settings panel (Game Menu → Options → AddOns → MunkeHub)
--
-- Uses the modern Settings API when present, falling back to the old
-- InterfaceOptions_AddCategory. Every toggle writes straight into MunkeHubDB
-- and takes effect immediately — no reload.
-- ---------------------------------------------------------------------------
local SettingsPanel = CreateFrame("Frame", "MunkeHubSettingsPanel")
SettingsPanel.name = "MunkeHub"

local spTitle = SettingsPanel:CreateFontString(nil, "OVERLAY", "GameFontNormalLarge")
spTitle:SetPoint("TOPLEFT", 16, -16)
spTitle:SetText("MunkeHub")

local spSub = SettingsPanel:CreateFontString(nil, "OVERLAY", "GameFontHighlightSmall")
spSub:SetPoint("TOPLEFT", spTitle, "BOTTOMLEFT", 0, -8)
spSub:SetWidth(520)
spSub:SetJustifyH("LEFT")
spSub:SetText("Guild hub settings. Changes apply immediately — no reload needed.")

-- One checkbox row. Returns the checkbox so callers can refresh it.
local function MakeCheckbox(parent, y, label, tooltip, key, onChange)
    local cb = CreateFrame("CheckButton", nil, parent, "InterfaceOptionsCheckButtonTemplate")
    cb:SetPoint("TOPLEFT", 20, y)
    cb.Text:SetText(label)
    cb.tooltipText = tooltip
    cb:SetScript("OnClick", function(self)
        if MunkeHubDB then MunkeHubDB[key] = self:GetChecked() and true or false end
        if onChange then onChange(self:GetChecked() and true or false) end
    end)
    cb.Refresh = function(self)
        self:SetChecked(MunkeHubDB and MunkeHubDB[key] and true or false)
    end
    return cb
end

local cbAutoScan = MakeCheckbox(SettingsPanel, -60,
    "Auto-scan the auction house when it opens",
    "When you open the auction house and the 15-minute cooldown is ready, start a full scan automatically.",
    "autoScanAH")

local cbLiveFlush = MakeCheckbox(SettingsPanel, -92,
    "Live sync (write data every 30 seconds)",
    "Writes your character data to disk every 30 seconds so the website updates without /reload. Turn off if you ever see stutter.",
    "liveFlush", function(on)
        if on and flushApiWorks then
            if not liveFlushTicker then
                liveFlushTicker = C_Timer.NewTicker(LIVE_FLUSH_INTERVAL, RefreshAndFlush)
            end
        elseif liveFlushTicker then
            liveFlushTicker:Cancel()
            liveFlushTicker = nil
        end
    end)

local cbSnipeAlerts = MakeCheckbox(SettingsPanel, -124,
    "Snipe alerts (toast + sound)",
    "Flash a toast and play a sound when a watched item drops to or under your target price.",
    "snipeAlerts")

local cbMinimap = MakeCheckbox(SettingsPanel, -156,
    "Show the minimap button",
    "Left-click opens the guild roster, right-click opens the auction house scan window.",
    "showMinimap", function(on)
        if MiniBtn then
            if on then MiniBtn:Show() else MiniBtn:Hide() end
        end
    end)

local cbBagTooltips = MakeCheckbox(SettingsPanel, -188,
    "Show auction value on bag item tooltips",
    "Hover an item in your bags to see what the last auction house scan says it is worth.",
    "bagTooltips")

local spHint = SettingsPanel:CreateFontString(nil, "OVERLAY", "GameFontDisableSmall")
spHint:SetPoint("TOPLEFT", 20, -222)
spHint:SetWidth(520)
spHint:SetJustifyH("LEFT")
spHint:SetText("Commands: /mh status · /mh roster · /mh ah · /mh scan · /mh snipe · /mh chatlog")

function SettingsPanel:Refresh()
    cbAutoScan:Refresh()
    cbLiveFlush:Refresh()
    cbSnipeAlerts:Refresh()
    cbMinimap:Refresh()
    cbBagTooltips:Refresh()
end

SettingsPanel:SetScript("OnShow", function(self) self:Refresh() end)

-- Register with whichever settings system this client has.
pcall(function()
    if Settings and Settings.RegisterCanvasLayoutCategory and Settings.RegisterAddOnCategory then
        local cat = Settings.RegisterCanvasLayoutCategory(SettingsPanel, "MunkeHub")
        Settings.RegisterAddOnCategory(cat)
    elseif InterfaceOptions_AddCategory then
        InterfaceOptions_AddCategory(SettingsPanel)
    end
end)

-- ---------------------------------------------------------------------------
-- Bag tooltips: show the last scan's value for an item (A6)
-- ---------------------------------------------------------------------------
local function ScanPriceFor(itemID)
    local scan = MunkeHubDB and MunkeHubDB.ahScanJSON
    if not scan or scan == "" or not itemID then return nil end
    -- the scan payload is {"i":<id>,"p":<copper>,"c":<count>} triples
    local pat = '"i":' .. itemID .. ',"p":(%d+)'
    local price = scan:match(pat)
    return tonumber(price)
end

-- Hook the container item tooltips (bag slots, bank, mail attachments).
local function HookBagTooltips()
    if not ContainerFrameItemButton_OnEnter then return end
    hooksecurefunc("ContainerFrameItemButton_OnEnter", function(button)
        if not (MunkeHubDB and MunkeHubDB.bagTooltips) then return end
        local bag = button:GetParent():GetID()
        local slot = button:GetID()
        local link = C_Container and C_Container.GetContainerItemLink and C_Container.GetContainerItemLink(bag, slot)
        if not link then return end
        local itemID = tonumber(link:match("item:(%d+)"))
        if not itemID then return end
        local copper = ScanPriceFor(itemID)
        if not copper or copper <= 0 then return end
        GameTooltip:AddLine(" ")
        GameTooltip:AddDoubleLine("MunkeHub value", fmtGold(copper), 0.78, 0.64, 0.30, 1, 1, 1)
        GameTooltip:Show()
    end)
end

-- ---------------------------------------------------------------------------
-- Core frame: load SavedVariables, then we're ready
-- ---------------------------------------------------------------------------
local core = CreateFrame("Frame", "MunkeHubFrame", UIParent)
local tickerStarted = false
core:RegisterEvent("ADDON_LOADED")
core:RegisterEvent("PLAYER_ENTERING_WORLD")
core:RegisterEvent("CHAT_MSG_ADDON")
core:RegisterEvent("TIME_PLAYED_MSG")
-- quest log changes: refresh the payload so the helper picks it up on the
-- next file write (/reload or logout — SavedVariables only hit disk then)
core:RegisterEvent("QUEST_LOG_UPDATE")
core:RegisterEvent("QUEST_ACCEPTED")
core:RegisterEvent("QUEST_TURNED_IN")
-- sniper: live browse-poll prices while the AH window is open.
-- Browse queries answer with AUCTION_HOUSE_BROWSE_RESULTS_UPDATED (see
-- Blizzard_AuctionHouseBrowseResultsFrame); REPLICATE_ITEM_LIST_UPDATE is
-- the full-snapshot event the scan uses. Listen to both so a price can
-- never be missed on a client that only fires one of them.
core:RegisterEvent("AUCTION_HOUSE_SHOW")
core:RegisterEvent("REPLICATE_ITEM_LIST_UPDATE")
core:RegisterEvent("AUCTION_HOUSE_BROWSE_RESULTS_UPDATED")
core:RegisterEvent("AUCTION_HOUSE_CLOSED")
-- live flush: these fire often enough to keep the website minutes-fresh
core:RegisterEvent("PLAYER_LEVEL_UP")
core:RegisterEvent("PLAYER_MONEY")
core:RegisterEvent("ZONE_CHANGED_NEW_AREA")
core:RegisterEvent("BAG_UPDATE_DELAYED")
core:RegisterEvent("PLAYER_EQUIPMENT_CHANGED")
core:RegisterEvent("SKILL_LINES_CHANGED")
-- PvP: honor/HK changes, battleground scoreboard + status, zone changes
core:RegisterEvent("PLAYER_PVP_KILLS_CHANGED")
core:RegisterEvent("CHAT_MSG_COMBAT_HONOR_GAIN")
core:RegisterEvent("UPDATE_BATTLEFIELD_SCORE")
core:RegisterEvent("UPDATE_BATTLEFIELD_STATUS")
core:RegisterEvent("ZONE_CHANGED")
core:SetScript("OnEvent", function(self, event, ...)
    if event == "CHAT_MSG_ADDON" then
        local prefix, message = ...
        ReceiveRelay(prefix, message)
        return
    end

    if event == "QUEST_LOG_UPDATE" or event == "QUEST_ACCEPTED" or event == "QUEST_TURNED_IN" then
        if MunkeHubDB then MunkeHubDB.questJSON = BuildQuestJSON() end
        FlushSavedVariables()
        return
    end

    -- live flush: a meaningful change happened, push it to disk right away
    if event == "PLAYER_LEVEL_UP" or event == "PLAYER_MONEY"
        or event == "ZONE_CHANGED_NEW_AREA" or event == "BAG_UPDATE_DELAYED"
        or event == "PLAYER_EQUIPMENT_CHANGED" or event == "SKILL_LINES_CHANGED" then
        RefreshAndFlush()
        return
    end

    -- PvP: honor / HK changed → rebuild + flush
    if event == "PLAYER_PVP_KILLS_CHANGED" or event == "CHAT_MSG_COMBAT_HONOR_GAIN" then
        if MunkeHubDB then
            MunkeHubDB.pvpJSON = BuildPvpJSON()
            MunkeHubDB.pvpKillsJSON = BuildPvpKillsJSON()
        end
        FlushSavedVariables()
        return
    end

    -- PvP: battleground scoreboard updated → refresh the BG payload
    if event == "UPDATE_BATTLEFIELD_SCORE" then
        if MunkeHubDB then MunkeHubDB.pvpBGJSON = BuildPvpBGJSON() end
        return
    end

    -- PvP: entering / leaving a battleground
    if event == "UPDATE_BATTLEFIELD_STATUS" then
        local inBG = InBattleground()
        if inBG and not PvpBGActive then
            PvpBGActive = true
            local score = ReadMyScore()
            PvpBGStartKB = score and score.kb or 0
            PvpBGStartDeaths = score and score.deaths or 0
        elseif not inBG and PvpBGActive then
            FinishBattleground()
            if MunkeHubDB then
                MunkeHubDB.pvpJSON = BuildPvpJSON()
                MunkeHubDB.pvpBGJSON = BuildPvpBGJSON()
            end
            FlushSavedVariables()
        end
        return
    end

    -- PvP: zone changed → refresh the heatmap payload
    if event == "ZONE_CHANGED" then
        if MunkeHubDB then MunkeHubDB.pvpJSON = BuildPvpJSON() end
        return
    end

    if event == "AUCTION_HOUSE_SHOW" then
        -- AH open: poll the wanted items every SNIPE_POLL seconds
        if MunkeHubDB then MunkeHubDB.ahOpen = true end
        SnipeState = SnipeState or {}
        PollSnipe()
        if not SnipeTicker then
            SnipeTicker = C_Timer.NewTicker(SNIPE_POLL, PollSnipe)
        end
        -- auto-scan: if the 15-min cooldown is ready, scan without a click
        if MunkeHubDB and MunkeHubDB.autoScanAH then
            local last = tonumber(MunkeHubDB.ahScanAt) or 0
            if (time() - last) >= AH_SCAN_COOLDOWN and not ScanFrame.inProgress then
                C_Timer.After(2, function()
                    if AHIsOpen() and not ScanFrame.inProgress then
                        StartAHScan()
                    end
                end)
            end
        end
        return
    end

    if event == "REPLICATE_ITEM_LIST_UPDATE" or event == "AUCTION_HOUSE_BROWSE_RESULTS_UPDATED" then
        OnSnipeResults()
        return
    end

    if event == "AUCTION_HOUSE_CLOSED" then
        if MunkeHubDB then MunkeHubDB.ahOpen = false end
        if SnipeTicker then SnipeTicker:Cancel(); SnipeTicker = nil end
        return
    end

    if event == "TIME_PLAYED_MSG" then
        -- async played time: (totalSeconds, levelSeconds) — store + rebuild
        local total = ...
        if MunkeHubDB and type(total) == "number" then
            MunkeHubDB.played = math.floor(total)
            MunkeHubDB.detailJSON = BuildDetailJSON()
        end
        return
    end

    if event == "PLAYER_ENTERING_WORLD" then
        -- silently refresh stats; WoW writes them to disk on /reload or logout
        if MunkeHubDB then
            MunkeHubDB.syncJSON = BuildSyncJSON(true)
            MunkeHubDB.detailJSON = BuildDetailJSON()
            MunkeHubDB.bagsJSON = BuildBagsJSON()
            MunkeHubDB.questJSON = BuildQuestJSON()
            MunkeHubDB.recipesJSON = BuildRecipesJSON()
            MunkeHubDB.craftJSON = BuildCraftJSON()
            MunkeHubDB.pvpJSON = BuildPvpJSON()
            MunkeHubDB.pvpKillsJSON = BuildPvpKillsJSON()
            MunkeHubDB.pvpBGJSON = BuildPvpBGJSON()
            -- the recipe cache loads lazily — rebuild once it's warm
            C_Timer.After(15, function()
                if MunkeHubDB then
                    MunkeHubDB.recipesJSON = BuildRecipesJSON()
                    MunkeHubDB.craftJSON = BuildCraftJSON()
                end
            end)
        end
        -- Chat logging: WoW writes Logs/WoWChatLog.txt live while this is on.
        -- The helper tails that file so the website's AI RP coach can see
        -- what is being said in game. /mh chatlog toggles it off.
        if LoggingChat and MunkeHubDB and MunkeHubDB.chatlog ~= false then
            LoggingChat(true)
        end
        -- played time is async: ask for it, TIME_PLAYED_MSG fills it in
        if RequestTimePlayed then RequestTimePlayed() end
        -- announce ourselves to the guild shortly after loading, then periodically
        C_Timer.After(5, BroadcastStats)
        if not tickerStarted then
            tickerStarted = true
            C_Timer.NewTicker(BROADCAST_INTERVAL, BroadcastStats)
        end
        -- live flush: probe the save API once, then flush every 30s so the
        -- website sees changes without waiting for /reload or logout.
        C_Timer.After(3, function()
            FlushSavedVariables() -- probe: sets flushApiWorks
            if flushApiWorks and MunkeHubDB and MunkeHubDB.liveFlush ~= false then
                if not liveFlushTicker then
                    liveFlushTicker = C_Timer.NewTicker(LIVE_FLUSH_INTERVAL, RefreshAndFlush)
                end
            end
        end)
        -- bag tooltips: hook once, the handler checks the toggle itself
        if not bagTooltipsHooked then
            bagTooltipsHooked = true
            HookBagTooltips()
        end
        -- PvP: hook the combat log chat frames once so kills are captured
        HookCombatLog()
        return
    end

    if event ~= "ADDON_LOADED" or ... ~= ADDON_NAME then return end

    MunkeHubDB = MunkeHubDB or {}
    for k, v in pairs(defaults) do
        if MunkeHubDB[k] == nil then MunkeHubDB[k] = v end
    end
    if C_ChatInfo then
        C_ChatInfo.RegisterAddonMessagePrefix(PREFIX)
    end
    UpdateMinimapPos()
    if MunkeHubDB.showMinimap == false and MiniBtn then MiniBtn:Hide() end

    self:UnregisterEvent("ADDON_LOADED")
    Print("loaded — type /munkehub for commands.")
end)

-- ---------------------------------------------------------------------------
-- Slash commands
-- ---------------------------------------------------------------------------
local function ShowHelp()
    Print("commands:")
    print("  |cffffffff/munkehub status|r            full pipeline report (scan, sniper, helper)")
    print("  |cffffffff/munkehub roster|r            guild roster window (relayed members)")
    print("  |cffffffff/munkehub sync|r              save character stats now")
    print("  |cffffffff/munkehub ah|r                open the auction house scan window")
    print("  |cffffffff/munkehub scan|r              scan the auction house now")
    print("  |cffffffff/munkehub snipe|r             poll watched items now (AH must be open)")
    print("  |cffffffff/munkehub chatlog|r           turn chat logging on/off (AI RP coach)")
end

-- Full pipeline report: every stage between "I pressed a button" and
-- "the website shows it", with its age. If something is stuck, this says
-- exactly WHERE it is stuck.
local function PrintStatus()
    local db = MunkeHubDB or {}
    local now = time()
    local ago = function(at)
        at = tonumber(at) or 0
        if at <= 0 then return "never" end
        local d = now - at
        if d < 60 then return d .. "s ago" end
        if d < 3600 then return math.floor(d / 60) .. "m ago" end
        return math.floor(d / 3600) .. "h ago"
    end

    Print("|cffffffff— pipeline status —|r")

    -- 1. auction house window
    if AHIsOpen() then
        print("  AH window:      |cffffffffopen|r")
    else
        print("  AH window:      |cffff4444closed|r (open it for scans + live prices)")
    end

    -- 2. full scan
    if ScanFrame.inProgress then
        print(string.format("  full scan:      |cffffffffRUNNING %ds%s|r",
            now - (ScanFrame.startedAt or now),
            ScanFrame.received and " (reading listings)" or " (waiting for server)"))
    else
        local last = tonumber(db.ahScanAt) or 0
        local n = 0
        if db.ahScanJSON and db.ahScanJSON ~= "" then
            for _ in gmatch(db.ahScanJSON, '"i":') do n = n + 1 end
        end
        local wait = AH_SCAN_COOLDOWN - (now - last)
        if n > 0 then
            print(string.format("  full scan:      |cffffffff%s listings, %s|r%s",
                n, ago(last),
                wait > 0 and string.format(" |cffaaaaaa(next in %d:%02d)|r",
                    math.floor(wait / 60), wait % 60) or " |cff00ff96(ready)|r"))
        else
            print("  full scan:      |cffff4444no scan yet|r")
        end
    end

    -- 3. sniper
    local wanted = SnipeWanted()
    local wantedN = 0
    if type(db.snipeWanted) == "table" then
        for _ in pairs(db.snipeWanted) do wantedN = wantedN + 1 end
    end
    if wantedN == 0 then
        print("  sniper:         |cffff4444no watched items|r (set gold alerts on the website)")
    else
        local prices = 0
        if db.snipeJSON and db.snipeJSON ~= "" then
            for _ in gmatch(db.snipeJSON, '%d+:') do prices = prices + 1 end
        end
        print(string.format("  sniper:         |cffffffff%d watched, %d priced, last poll %s|r",
            wantedN, prices, ago(db.snipeAt)))
    end

    -- 4. disk flush (the step everyone forgets)
    if flushApiWorks == true then
        print(string.format("  live flush:     |cff00ff96ON|r every %ds (%d flushes, last %s)",
            LIVE_FLUSH_INTERVAL, flushCount, ago(lastFlushAt)))
    elseif flushApiWorks == false then
        print("  live flush:     |cffff4444unavailable|r — SavedVariables only write on /reload or logout")
    else
        print("  live flush:     |cffaaaaaa not probed yet|r (wait a few seconds after login)")
    end
    print("  on disk:        |cffffffff/reload or logout|r also writes SavedVariables — the helper only reads the file")
end

SLASH_MUNKEHUB1 = "/munkehub"
SLASH_MUNKEHUB2 = "/mh"
SlashCmdList["MUNKEHUB"] = function(msg)
    local cmd, rest = strmatch(msg or "", "^%s*(%S+)%s*(.-)%s*$")
    cmd = cmd and strlower(cmd)

    if cmd == "sync" then
        SyncStats()
    elseif cmd == "roster" then
        RosterWindow:Show()
        RosterWindow.Refresh()
    elseif cmd == "ah" then
        ScanWindow:Show()
        ScanWindow.Refresh()
    elseif cmd == "scan" then
        StartAHScan()
    elseif cmd == "snipe" then
        PollSnipe()
        Print("sniper: polling wanted items (needs the AH window open).")
    elseif cmd == "chatlog" then
        -- toggle chat logging (the helper tails the log for the AI RP coach)
        local on = not (MunkeHubDB and MunkeHubDB.chatlog == false)
        if MunkeHubDB then MunkeHubDB.chatlog = not on end
        if LoggingChat then LoggingChat(not on) end
        Print("chat logging " .. (on and "|cffff2020OFF|r" or "|cff00ff96ON|r") ..
            " — the helper uploads your recent chat so the website AI coach can help you RP.")
    elseif cmd == "status" then
        PrintStatus()
        local relay = MunkeHubDB and MunkeHubDB.relayJSON or ""
        local relayCount = 0
        for _ in gmatch(relay, '"name"') do relayCount = relayCount + 1 end
        Print("relayed members: |cffffffff" .. relayCount .. "|r")
    else
        ShowHelp()
    end
end