package models

import (
	errors "errors"
	strings "strings"
	time "time"

	db "flyovernotifier/server/db"
	encryption "flyovernotifier/server/encryption"
	geo "flyovernotifier/server/geo"
)

// What a person searched the map for, so that the next time needs no
// provider. One record holds all of one person's: where someone looks is
// theirs alone.

const (
	// PlaceSearchesMost is how many are kept for one person. The one used
	// longest ago gives way.
	PlaceSearchesMost = 200
	// PlaceTextMax bounds a name or a query, in bytes.
	PlaceTextMax = 600
)

// PlaceBox is the part of the map that shows a place.
type PlaceBox struct {
	South float64 `json:"south"`
	North float64 `json:"north"`
	West  float64 `json:"west"`
	East  float64 `json:"east"`
}

type FoundPlace struct {
	Name   string    `json:"name"`
	Label  string    `json:"label"`
	Center geo.Point `json:"center"`
	View   PlaceBox  `json:"view"`
}

// PlaceSearch is one search and what it found.
type PlaceSearch struct {
	Provider string       `json:"provider"`
	Query    string       `json:"query"`
	Places   []FoundPlace `json:"places"`
	// Around is where it was asked from, as places.Question.Around names it.
	Around string `json:"around,omitempty"`
	// Picked is a suggestion someone chose: one place, not every match of
	// the query, so it is not the answer to the query typed out in full.
	Picked bool      `json:"picked,omitempty"`
	UsedAt time.Time `json:"used_at"`
	// ExpiresAt is when the provider wants it forgotten, zero for never.
	ExpiresAt time.Time `json:"expires_at,omitzero"`
}

type placeSearches struct {
	UserID   uint64        `json:"user_id"`
	Searches []PlaceSearch `json:"searches"`
}

func ( search *PlaceSearch ) expired( now time.Time ) ( result bool ) {
	result = search.ExpiresAt.IsZero() == false && now.After( search.ExpiresAt )
	return
}

// placeQuery is a query as two are compared.
func placeQuery( query string ) ( result string ) {
	result = strings.ToLower( strings.Join( strings.Fields( query ) , " " ) )
	return
}

func ( search *PlaceSearch ) same( other *PlaceSearch ) ( result bool ) {
	if search.Provider != other.Provider || search.Picked != other.Picked { return }
	if search.Picked {
		result = len( search.Places ) == 1 && len( other.Places ) == 1 && search.Places[ 0 ].Label == other.Places[ 0 ].Label
		return
	}
	result = placeQuery( search.Query ) == placeQuery( other.Query )
	return
}

// PlaceSearches is a person's searches with one provider, the last used
// first. Expired ones are left out.
func PlaceSearches( store *db.Store , user_id uint64 , provider string ) ( searches []PlaceSearch , err error ) {
	searches = []PlaceSearch{}
	held := &placeSearches{}
	err = store.Get( db.BucketPlaceSearches , encryption.Uint64ToBytes( user_id ) , held )
	if errors.Is( err , db.ErrNotFound ) { err = nil }
	now := time.Now()
	for _ , each := range held.Searches {
		if each.Provider == provider && each.expired( now ) == false { searches = append( searches , each ) }
	}
	return
}

// FindPlaceSearch is what the same search found before from the same place,
// nil when it is new.
func FindPlaceSearch( store *db.Store , user_id uint64 , provider string , query string , around string ) ( found *PlaceSearch , err error ) {
	searches , err := PlaceSearches( store , user_id , provider )
	if err != nil { return }
	wanted := &PlaceSearch{ Provider: provider , Query: query }
	for index := range searches {
		if searches[ index ].same( wanted ) && searches[ index ].Around == around {
			found = &searches[ index ]
			return
		}
	}
	return
}

// RememberPlaceSearch puts a search first, in place of the same one before.
// One that found nothing is not kept.
func RememberPlaceSearch( store *db.Store , user_id uint64 , search PlaceSearch ) ( err error ) {
	if len( search.Places ) == 0 { return }
	now := time.Now().UTC()
	search.UsedAt = now
	id := encryption.Uint64ToBytes( user_id )
	err = store.Write( func( tx *db.Tx ) ( tx_err error ) {
		held := &placeSearches{ UserID: user_id }
		tx_err = tx.Get( db.BucketPlaceSearches , id , held )
		if tx_err != nil && errors.Is( tx_err , db.ErrNotFound ) == false { return }
		kept := []PlaceSearch{ search }
		for index := range held.Searches {
			each := &held.Searches[ index ]
			if len( kept ) == PlaceSearchesMost { break }
			if each.same( &search ) == false && each.expired( now ) == false { kept = append( kept , *each ) }
		}
		held.Searches = kept
		tx_err = tx.Put( db.BucketPlaceSearches , id , held )
		return
	} )
	return
}

// ClearPlaceSearches forgets all of a person's searches, with every provider.
func ClearPlaceSearches( store *db.Store , user_id uint64 ) ( err error ) {
	err = store.Delete( db.BucketPlaceSearches , encryption.Uint64ToBytes( user_id ) )
	if errors.Is( err , db.ErrNotFound ) { err = nil }
	return
}

// dropExpiredSearchesTx removes what a provider wants forgotten.
func dropExpiredSearchesTx( tx *db.Tx , now time.Time ) ( removed int , err error ) {
	changed := []*placeSearches{}
	err = tx.ForEach( db.BucketPlaceSearches , func() any { return &placeSearches{} } , func( _ []byte , item any ) bool {
		held := item.( *placeSearches )
		kept := []PlaceSearch{}
		for _ , each := range held.Searches {
			if each.expired( now ) == false { kept = append( kept , each ) }
		}
		if len( kept ) < len( held.Searches ) {
			removed += len( held.Searches ) - len( kept )
			held.Searches = kept
			changed = append( changed , held )
		}
		return true
	} )
	if err != nil { return }
	for _ , held := range changed {
		if err = tx.Put( db.BucketPlaceSearches , encryption.Uint64ToBytes( held.UserID ) , held ); err != nil { return }
	}
	return
}

// SetPlaceProvider stores which provider a person searches with.
func SetPlaceProvider( store *db.Store , user_id uint64 , name string ) ( err error ) {
	err = changePrefs( store , user_id , func( prefs *FlyoverPrefs ) { prefs.PlaceProvider = name } )
	return
}
