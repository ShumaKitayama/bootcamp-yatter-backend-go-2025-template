package yweet

import (
	"time"
	"unicode/utf8"
	"yatter-backend-go/app/domain/object/user"
	"yatter-backend-go/pkg/errors"
)

type ImageAttachment struct {
	id          uint64
	imageID     uint64
	yweetID     uint64
	attachType  string
	url         string
	description *string
	createdAt   time.Time
}

type Yweet struct {
	id               uint64
	accountID        uint64
	content          string
	createdAt        time.Time
	user             *user.User
	imageAttachments []*ImageAttachment
}

// NewYweet でYweetを新規作成する
// 新規Yweet作成時にこちらのファクトリメソッドを使うこと
func NewYweet(accountID uint64, content string) (*Yweet, error) {
	yweet := &Yweet{}
	now := time.Now().In(time.FixedZone("Asia/Tokyo", 9*60*60))

	if err := yweet.SetAccountID(accountID); err != nil {
		return nil, err
	}

	if err := yweet.SetContent(content); err != nil {
		return nil, err
	}

	if err := yweet.SetCreatedAt(now); err != nil {
		return nil, err
	}

	return yweet, nil
}

// ReconstructYweet でYweetを再構築する
// RepositoryでDBからロードする場合にこちらのファクトリメソッドを使うこと
func ReconstructYweet(id uint64, accountID uint64, content string, createdAt time.Time) (*Yweet, error) {
	yweet := &Yweet{}

	if err := yweet.SetID(id); err != nil {
		return nil, err
	}

	if err := yweet.SetAccountID(accountID); err != nil {
		return nil, err
	}

	if err := yweet.SetContent(content); err != nil {
		return nil, err
	}

	if err := yweet.SetCreatedAt(createdAt); err != nil {
		return nil, err
	}

	return yweet, nil
}

// NewImageAttachment で ImageAttachment を新規作成する
func NewImageAttachment(imageID uint64, url string, description *string) (*ImageAttachment, error) {
	attachment := &ImageAttachment{}
	now := time.Now().In(time.FixedZone("Asia/Tokyo", 9*60*60))

	if err := attachment.SetImageID(imageID); err != nil {
		return nil, err
	}

	if err := attachment.SetType("image"); err != nil {
		return nil, err
	}

	if err := attachment.SetURL(url); err != nil {
		return nil, err
	}

	if err := attachment.SetDescription(description); err != nil {
		return nil, err
	}

	if err := attachment.SetCreatedAt(now); err != nil {
		return nil, err
	}

	return attachment, nil
}

// ReconstructImageAttachment で ImageAttachment を再構築する
func ReconstructImageAttachment(id, imageID, yweetID uint64, attachType, url string, description *string, createdAt time.Time) (*ImageAttachment, error) {
	attachment := &ImageAttachment{}

	if err := attachment.SetID(id); err != nil {
		return nil, err
	}

	if err := attachment.SetImageID(imageID); err != nil {
		return nil, err
	}

	if err := attachment.SetYweetID(yweetID); err != nil {
		return nil, err
	}

	if err := attachment.SetType(attachType); err != nil {
		return nil, err
	}

	if err := attachment.SetURL(url); err != nil {
		return nil, err
	}

	if err := attachment.SetDescription(description); err != nil {
		return nil, err
	}

	if err := attachment.SetCreatedAt(createdAt); err != nil {
		return nil, err
	}

	return attachment, nil
}

func (y *Yweet) SetID(id uint64) error {
	if !(id >= 1) {
		return errors.ErrInternal.WithDevMessage("id must be more than 0")
	}

	y.id = id
	return nil
}

func (y *Yweet) SetAccountID(accountID uint64) error {
	if !(accountID >= 1) {
		return errors.ErrInternal.WithDevMessage("account_id must be more than 0")
	}

	y.accountID = accountID
	return nil
}

func (y *Yweet) SetContent(content string) error {
	// コンテンツは1文字以上であること
	if !(utf8.RuneCountInString(content) >= 1) {
		return errors.ErrInternal.WithDevMessage("content must be more than 1 character")
	}

	// コンテンツは280文字以下であること
	if !(utf8.RuneCountInString(content) <= 280) {
		return errors.ErrInternal.WithDevMessage("content must be less than 280 characters")
	}

	y.content = content
	return nil
}

func (y *Yweet) SetCreatedAt(createdAt time.Time) error {
	// createdAtはYatterサービス開始時以降であること
	yatterLaunchedAt := time.Date(2025, 4, 1, 0, 0, 0, 0, time.FixedZone("Asia/Tokyo", 9*60*60))
	if !createdAt.After(yatterLaunchedAt) {
		return errors.ErrInternal.WithDevMessage("createdAt must be after yatter launched")
	}

	// createdAtは未来の日付でないこと
	if createdAt.After(time.Now()) {
		return errors.ErrInternal.WithDevMessage("createdAt must not be in the future")
	}

	// createdAtのタイムゾーンはJSTであること
	jst := time.FixedZone("Asia/Tokyo", 9*60*60)
	jstCreatedAt := createdAt.In(jst)
	if !createdAt.Equal(jstCreatedAt) {
		return errors.ErrInternal.WithDevMessage("createdAt must be in JST")
	}

	y.createdAt = createdAt
	return nil
}

func (y *Yweet) SetUser(user *user.User) error {
	if user == nil {
		return errors.ErrInternal.WithDevMessage("user cannot be nil")
	}

	y.user = user
	return nil
}

func (y *Yweet) SetImageAttachments(attachments []*ImageAttachment) error {
	y.imageAttachments = attachments
	return nil
}

// Getters
func (y *Yweet) ID() uint64 {
	return y.id
}

func (y *Yweet) AccountID() uint64 {
	return y.accountID
}

func (y *Yweet) Content() string {
	return y.content
}

func (y *Yweet) CreatedAt() time.Time {
	return y.createdAt
}

func (y *Yweet) User() *user.User {
	return y.user
}

func (y *Yweet) ImageAttachments() []*ImageAttachment {
	return y.imageAttachments
}

// ImageAttachment methods
func (ia *ImageAttachment) SetID(id uint64) error {
	if !(id >= 1) {
		return errors.ErrInternal.WithDevMessage("id must be more than 0")
	}

	ia.id = id
	return nil
}

func (ia *ImageAttachment) SetImageID(imageID uint64) error {
	if !(imageID >= 1) {
		return errors.ErrInternal.WithDevMessage("image_id must be more than 0")
	}

	ia.imageID = imageID
	return nil
}

func (ia *ImageAttachment) SetYweetID(yweetID uint64) error {
	if !(yweetID >= 1) {
		return errors.ErrInternal.WithDevMessage("yweet_id must be more than 0")
	}

	ia.yweetID = yweetID
	return nil
}

func (ia *ImageAttachment) SetType(attachType string) error {
	if attachType == "" {
		attachType = "image"
	}

	ia.attachType = attachType
	return nil
}

func (ia *ImageAttachment) SetURL(url string) error {
	if url == "" {
		return errors.ErrInternal.WithDevMessage("url cannot be empty")
	}

	ia.url = url
	return nil
}

func (ia *ImageAttachment) SetDescription(description *string) error {
	ia.description = description
	return nil
}

func (ia *ImageAttachment) SetCreatedAt(createdAt time.Time) error {
	// createdAtはYatterサービス開始時以降であること
	yatterLaunchedAt := time.Date(2025, 4, 1, 0, 0, 0, 0, time.FixedZone("Asia/Tokyo", 9*60*60))
	if !createdAt.After(yatterLaunchedAt) {
		return errors.ErrInternal.WithDevMessage("createdAt must be after yatter launched")
	}

	// createdAtは未来の日付でないこと
	if createdAt.After(time.Now()) {
		return errors.ErrInternal.WithDevMessage("createdAt must not be in the future")
	}

	// createdAtのタイムゾーンはJSTであること
	jst := time.FixedZone("Asia/Tokyo", 9*60*60)
	jstCreatedAt := createdAt.In(jst)
	if !createdAt.Equal(jstCreatedAt) {
		return errors.ErrInternal.WithDevMessage("createdAt must be in JST")
	}

	ia.createdAt = createdAt
	return nil
}

// ImageAttachment Getters
func (ia *ImageAttachment) ID() uint64 {
	return ia.id
}

func (ia *ImageAttachment) ImageID() uint64 {
	return ia.imageID
}

func (ia *ImageAttachment) YweetID() uint64 {
	return ia.yweetID
}

func (ia *ImageAttachment) Type() string {
	return ia.attachType
}

func (ia *ImageAttachment) URL() string {
	return ia.url
}

func (ia *ImageAttachment) Description() *string {
	return ia.description
}

func (ia *ImageAttachment) CreatedAt() time.Time {
	return ia.createdAt
}
