export function getMounthOptionDate(mounthOption){
    // カレンダーの日付
    let calendarDate = new Date();
    // オプションの月にカレンダーの日付を更新
    if (mounthOption){
        // オプションが数値ではない場合はエラーを表示する
        const mounthNumber= Number.parseInt(mounthOption, 10);
        if (Number.isNaN(mounthNumber)) {
            throw new Error(`${mounthOption} is neither a month number (1..12) nor a name`);
        }
        // オプションの月が不正の場合はエラー文を表示する
        if (!(mounthNumber >= 1 && mounthNumber <= 12)){
            throw new Error(`${mounthNumber} is neither a month number (1..12) nor a name`);
        }
        // カレンダーの日付を更新
        calendarDate = new Date(calendarDate.getFullYear(), mounthNumber - 1, 1);
    }
    return calendarDate;
}