package subtitlematch

import "strings"

// languageWords are the most frequent words of each language, most frequent first.
// Lists of about one length make the shares comparable. Counted in sentences of Tatoeba;
// see docs/design.md.
var languageWords = map[string][]string{
	"en": strings.Fields(`the to i a is you of in it this for was he my that have we his on at are with me and not
		your will be as him do there what by all from don't had has can like up out go her time
		no when an if were about our very i'm how but please one good so get would come been am
		must than take she people should know more man see it's new here some make work day did
		last us much now two can't may could many going want made book went who got any money
		school they long into way well over off too car house english think home after before
		i'll or yes just yeah`),
	"es": strings.Fields(`de la el a que no en es un él se me una por los su ella mi lo con las y está para le más
		al qué te del yo este tiene esta muy si tu como fue ha casa son tengo estoy hay cuando
		pero estaba todo favor puede tiempo aquí puedo sus mucho dos hacer tan bien todos gusta
		mañana he nada vez eso trabajo siempre ser era ya ir hace nunca día dinero padre nos ese
		quiero años cómo libro sin ahora vida o ellos algo hoy soy dijo tienes mejor había
		hombre dónde tú antes poco sobre quién tarde puedes mis voy inglés esa creo están va ver
		estás ayer hasta sé coche has madre sí así oh dios ven`),
	"pt": strings.Fields(`o de a que não é você eu um ele se uma para está em me ela com do por e no os mais da na
		meu as muito tem seu sua como foi minha estou isso à ao são este mas casa quando há
		estava esta pode tenho já aqui ser quem fazer vocês vai bem te tempo eles posso quero
		todos nós nada onde favor lhe dia quer era hoje nunca ir tudo sou sabe tão nos pai livro
		agora disse estão sei só sempre mesmo vez lo dos anos vou ter mim ainda sem gosto
		dinheiro seus bom sobre vida noite carro dele ou esse gostaria homem todo dois ver
		pessoas ontem quanto trabalho melhor até pouco sim assim deus vem`),
	"fr": strings.Fields(`de la le il je à est pas un les que a ne tu vous en ce une pour elle dans nous des j'ai
		du et son au plus c'est me mon se suis cette qui avec sont sa sur fait moi tout si lui
		était par qu'il y faire te ma n'est très on bien temps ils ses être ça mais été peux
		comme s'il votre peut beaucoup quand as deux tous ton jamais maison ont où dit veux toi
		père s'est rien peu même n'ai toujours ici mes dois livre notre m'a chose encore trop
		aussi fois va vie monde comment aux là travail train bon voir ou es t dire ces voiture
		cela avait sans d'un ta oui viens`),
	"de": strings.Fields(`ich ist sie die er der nicht das zu du es ein in hat den eine auf und habe mit wir sich
		mir wie war von dass einen was an mich als dem sind im für kann um haben aus sein so
		wenn ihr meine mein nach bin wird man sehr dich ihn hast noch bitte seine uns dir diese
		vor wurde zum dieses einem gut aber werden am des heute ihm immer mehr ihre hier viel
		dieser keine nur gehen einer muss über hatte gibt viele werde auch schon weiß bei etwas
		leben da zeit alle bist nichts morgen machen oder kein deine geld zwei wo wer vater buch
		haus würde gestern alles mal kannst können uhr tag essen ja komm willst gott jetzt`),
	"it": strings.Fields(`è non di la il a che un sono io in ha per una mi ho le i lui si con e da lei questo più
		questa mio del come lo molto ci al mia cosa suo ti era sei sua alla me se gli essere
		casa fare della sta mai hai noi loro tu qui così perché fatto voglio quando dei piace
		posso stato tutti c'è voi tutto nel chi solo ma andare sia sempre due ora ancora può
		delle quello tempo sto siamo vi prima abbiamo hanno troppo lavoro tuo libro bene fa
		nella te tua quella dove bisogno ad giorno siete avete detto anche ero quel so ne oggi
		uno anni qualcosa alle po grande parlare ieri sì dai vieni dio quanto`),
	"nl": strings.Fields(`ik de is het een je niet dat in hij van zijn te heb ze mijn op heeft was we wat met voor
		ben er en aan u me om naar kan dit haar geen als hebben wil deze mij uit hem jullie die
		zal maar moet dan zou doen nog weet veel waar zo zij hoe hier gaan goed had meer waarom
		over al bent ons wie nodig ga of uw hebt jij bij laat nu heel gaat iets moeten huis ge
		kunnen zich hou tijd nooit erg door graag jaar niets denk ook altijd laten eten worden
		twee zien werd daar alleen geld leven alles vandaag zei wordt boek mensen wij echt dag
		houdt tot jouw auto wanneer ja kom lekker nee`),
	"pl": strings.Fields(`nie się jest w to na do że z czy co i jak on o mi mnie ma po za tego jestem ten bardzo
		ona mam są był tak tym od już jego jesteś ci go kiedy jej dla ale mogę mój domu być może
		tylko było chcę tu będzie proszę nigdy pan gdzie cię ta jeszcze coś przez zrobić sobie
		dobrze nic mu była by niż ze zawsze tej kto tam ja teraz a wszystko dlaczego żeby wiem
		masz powiedział dużo jeśli chciałbym możesz dziś wczoraj muszę mówi moje lubię więcej
		wszyscy ciebie naprawdę tę chce miał chcesz lubi moja iść byłem ją myślę jutro bez czasu
		wiele ty samochód dzieci musisz nas czas tutaj oni przed lat ojciec chodź boże`),
	"cs": strings.Fields(`se je to jsem na že si v co mi s a jsi do mě byl o už z jak má jsme není jsou za proč
		mám by ti tak rád řekl měl bych pro ještě ten ho ve jste kdo tam ale k když tu tady aby
		kde jako než nikdy být nic velmi bude tě můj mu jeho něco tohle udělat udělal já své
		chci moje ty teď dnes od nikdo byla moc bylo máš jít nás hodně jen ji všechno toho po
		vás myslím dělat chtěl jí prosím vám kdy práci kolik nám bys všichni ne nemám dobře
		jestli tento ta děti den auto chce čas před včera nemá abych sám lidé ani mohl práce tím
		nebo ano pojď sem víc`),
	"sk": strings.Fields(`je sa som to si na v že čo a ako nie sú mi ste má do by o po prečo mám veľmi sme kde z s
		bol ti rád tu kto ma ja už toto všetko za ťa ho môj dnes bola jej aby máš prosím pre
		ešte nič moja vás chcem vám povedal koľko neviem mu byť zajtra ju jeho nikdy ich niečo
		aj ísť ale veľa každý od dobre vo ty tam myslím ak včera máte deň teraz keď pravdu tak
		viem kedy bude hovorí čas bolo urobiť on boli mal alebo aké tento moje knihu len ani
		videl vieš naozaj vždy tri ďakujem tvoj máme niekedy môžem k ona dobrý všetci so meno
		chceš jazyk majú áno poď sem viac`),
	"sv": strings.Fields(`jag är det inte att du en på har i han var vi här mig hon för den om med till och kan
		ett vad dig som de av min ni kommer hur vill sig så skulle ska mycket göra honom måste
		tycker hade där din ut ha vet nu vara alla när varför man behöver gå ingen oss bara upp
		gör går sin än gillar henne mitt bra er finns kom någon ta från hans vem aldrig många
		dag åt tror får något detta fick ser blev gick två efter men alltid eller lite sa allt
		mina gjorde såg väldigt älskar borde kunde över talar tog få sitt känner dem igen ge bor
		ditt tre fortfarande bil ville in ja hit mer gud nej`),
	"da": strings.Fields(`er jeg i at en har det ikke du han til på for og var et med der mig kan af hun den vi
		min de dig vil hvad om så ved hvor som her meget blev sig ham din sin denne alle skal
		være havde dette dag går lide fra noget godt ud os mange op man have end hende hvorfor
		ingen mit hans to år men kommer ville kunne tog hvem nu over efter aldrig gøre mine tror
		taler lad kun sagde tre eller hvis alt tager bor må brug dem kom gå gik elsker se god
		penge bil selv hund mor morgen vores ser ønsker lige hendes bliver tage da far dit altid
		hvordan få hele hus ja mere gud nej`),
	"no": strings.Fields(`jeg er det ikke du i å en har på han til meg og med hun for var av vi at som kan deg vil
		et så den hva de om dette min hvor seg denne noe skal må ha veldig ble hadde vet kommer
		liker oss gjøre når være ham ut fra noen mye din går her dere dag alle henne hvorfor
		bare aldri enn gå tror ingen skulle mange sin nå men gjør etter blir bli kunne trenger
		alt ville opp mer hvem ta hvordan hans vært se alltid ser la sa igjen dem der snakker
		hvis bor tre nok kom to mitt hele mine si over gjorde gang litt sier få god år eller før
		snakke ingenting ja hit godt gud nei`),
	"fi": strings.Fields(`on hän ei en että ole se minä oli ja olen mitä sinä tämä minun kuin sinun hänen niin sen
		kun ovat minulle minulla olet onko minua voi sitä he jos paljon nyt kaikki koskaan vain
		älä ollut et todella olla me hyvin mutta miksi tehdä siitä sinua täällä mitään tuo
		täytyy kuinka kanssa joka miten tämän olisi hyvä haluan oletko sinulle mennä te häntä
		mikä sinulla aina vähän missä vielä pitää meidän tänään tätä tässä tulee pitäisi jo
		tietää puhua enää osaa liian kuka mä juuri tiedä jotain olemme saa hänellä aikaa halua
		koko meni eivät hänet olin minusta kaksi eilen kolme pidä ennen kiitos anteeksi kotiin
		emme sitten ikinä hänelle tuota voisitko rahaa huomenna minut ihan tuli pidän joo tule
		tänne lisää kyllä jumala`),
	"tr": strings.Fields(`bir o bu için çok onun ben var onu i ne ve kadar daha her iyi bana zaman benim ona şey
		değil mi etti ile lütfen olduğunu mı onlar beni gibi en hiç yok önce sanırım biz
		istiyorum nasıl hakkında biraz dün olarak sonra sana yeni büyük iki gün fazla burada
		şimdi yardım sadece oldu senin saat kız de gece misin bütün verdi üç onunla da seni
		gerçekten yıl bugün söyledi niçin güzel asla uzun görünüyor vardı fransızca musun sen
		yarın aldı para adam geldi yaptı ngilizce sık geri gitti ki araba zorunda hava nerede
		tekrar miyim mu geçen eve kim bunu geç yemek nedir sabah doğru şu birkaç erkek kitap on
		şeyi çocuk fakat tarafından az akşam hâlâ hafta evet gel buraya hayır tamam`),
	"hu": strings.Fields(`a az nem hogy egy van ez meg volt és is már ezt el nagyon még ha kell ne én csak vagy
		azt nekem most vagyok ki mint mi itt ő sem mit jó minden nincs te miért mindig de ma sok
		olyan neked úgy amit jól tudom lesz lehet nagy volna hol két neki új be fel ember tegnap
		engem amikor milyen túl le őt éva mert vannak tud mindent nap szép tudok aki egész mikor
		ilyen akarok fog valamit után holnap semmit voltam valami soha mindenki senki ott semmi
		péter szeretnék kis béla velem kérem e ön könyvet sokat ebben vele tudja három majd több
		szeretem láttam elég tudod miatt lenne kellett vagyunk előtt apám rossz este lett igen
		gyere ide istenem`),
	"ro": strings.Fields(`să a de nu este în o am la că un și cu pe ce mai sunt pentru se asta el te fost ai e mi
		din mă au s lui i care ea trebuie fi ar va are foarte ei l meu era pot când ca mea îmi
		acest ne mult voi eu spus făcut această dacă face ți cred place aici vă bine ești poate
		așa cum vreau m unde noi acum dar mine știu nevoie poți ceva timp îi fac trebui rog
		decât despre cine cât prea spune mare ta tine într încă cel multe aș atât vrea nici ani
		putea doar tu le fie niciodată fără acasă chiar n pare nimic tot al după facă știe da
		vino doamne`),
	"id": strings.Fields(`aku tidak yang di dia saya itu ini kamu apa akan ada dengan bisa ke adalah dan kita
		untuk kami dari sudah apakah pergi ingin mereka orang anda bahasa tahu suka lebih hari
		sangat makan kau harus dalam sedang punya anak mana pada banyak sini jangan tahun semua
		buku benar pernah mau bukan seorang lagi rumah masih melihat siapa baik datang tinggal
		sekarang belajar berapa kalau melakukan saja telah satu hal waktu tidur seperti belum
		sebuah berbicara baru memiliki menjadi jam karena mobil sama dua tolong kenapa ia malam
		juga tiga bahwa kalian sekali dapat mungkin kota hanya bagaimana terlalu bekerja ya laki
		saat sampai sakit membeli terjadi tentang air selalu setiap uang inggris kemarin membaca
		perlu salah pun sekolah enak iya tuhan`),
	"vi": strings.Fields(`tôi không có bạn là đã ấy anh một của đi đó cô làm người ta sẽ ở chúng này nói thể được
		cho đang gì phải với đến biết cái muốn trong rất con vào thích nhà ra nào nó để họ việc
		đây và về bị mình khi những tiếng ăn điều giờ học lại ai nhiều thấy rồi hãy cả như hơn
		ngày thế sao nghĩ ông mà xe từ bao nên cần chưa thì sự cũng sống đâu rằng vì đừng qua
		hôm vậy chuyện quá còn đầu năm mọi nay lúc nữa thành thật thứ trên cậu mua ý công sách
		chỉ trước nước tiền nếu tin tại em máy mẹ tốt trời mới nghe vâng`),
	"ca": strings.Fields(`la el no de a és que un en va per una i els les ha al amb em vaig més es ell hi ella ho
		del com molt està què meu si li fer això he aquest aquesta fa té ser tot són quan dir
		meva puc seva jo tinc et seu qui vull però cap ja mai era temps estic anar res casa
		sempre has dia pot me aquí van tu on us te veure dels se estava ara ens encara sóc ets
		bé sap anys o fet parlar tots tan avui fins vas llibre cotxe abans menjar cosa cada mi
		pots teva sé tens ningú vida pel dos perquè gran mare tres sobre sense crec tant als`),
	"gl": strings.Fields(`a o que non é de un e os unha en do as se para por máis da el ao está no meu son na ela
		á hai ten súa miña seu con teño como moi cando este esta me todo foi eu pero quen facer
		ser dos teu moito aquí mañá vida pode nada estou só tempo sen casa sempre hoxe seus pola
		era agora ti podo onde nunca iso estaba ben das amor vai túa home tes xa día noite ou
		pai isto polo tan todos favor quero podes moitas mundo aos novo dous min lle estás
		inglés ver nai mellor sei traballo algo anos te ese mesmo aínda coma ás nos están lingua
		pouco fai che coa`),
	"hr": strings.Fields(`je se u sam ne da li na to što mi i su nije on za si od ti ja te smo me s ona gdje ovo
		će mogu nisam bio ću kako tko bi dobro o ima moja moj ga imam više koji danas još bila
		kada zašto sve uvijek želim vrijeme jako koliko svoje nego bih jesi biti znam ovdje
		rekao možeš ljudi ako samo ići može nema bilo svoj molim nešto prije puno taj iz kao
		ovaj dan mislim sa želiš svi mnogo čovjek tako do ju sada vrlo trebao vremena ništa živi
		volim tvoj doći ili tamo posao sviđa mu tu život radi kad mogao sutra nemam a knjiga
		otišao svoju ta oni bez knjigu vrata`),
	"sl": strings.Fields(`je sem ne v se govorite in govoriš to da na kaj so zelo si ni za govorim mi lahko glavno
		bi ki ime me jaz kako koliko moj ima moja moje danes iz bil ta kot zakaj vse jezik on
		kje ona bo še ti po dan bila z ga vedno živi nikoli imam s ste prosim če kdaj nisem smo
		kar tvoj naj svojo zdaj biti bilo ko dobro več angleško bom od oče živijo ura lepa
		veliko kdo že imajo imaš lepo jo vem te boš pa nič nekaj ljudje a tega kdor stane nimam
		jutri knjigo življenje všeč o jih voda živali dežela časa star prijatelj tako vsi rad
		pred sta pomeni tudi težka špansko hvala`),
	"lt": strings.Fields(`aš tu jis yra ar kad tai ji man mes į jūs mano ir su savo buvo ką iš jie labai kaip kas
		tau jo ne tą čia tavo taip turi mane apie kur dar daug kodėl jį už jos reikia to jau tik
		per dabar nori gali bet jam kada esu noriu jūsų tave nieko nors tomui nuo mūsų ant mums
		niekada ten tas ją nėra visi turiu kalba šiandien šitą jums manęs šitas dėl o kiek
		patinka be kai gerai visada jeigu prašau daugiau jai tavęs ko tomą po esi eiti pat
		padaryti būti negaliu daryti žinau tikrai viską prie rytoj bus jų vakar laiko dieną
		vienas niekas visą šita šito prieš pasakyti pinigų mus metų atrodo iki`),
	"lv": strings.Fields(`ir es man vai tu to tas ka viņš nav par bija ar esmu viņa kā ko tā un no mēs tev uz kas
		ļoti mani jūs lai viņi tik daudz esi kāpēc viņam mums būt savu viņu bet patīk ne var
		pārāk tevi ja tikai kaut jums šī darīt neesmu lūdzu kur nepatīk jau mana kad šeit nevaru
		šodien labi šo cik visu pēc vēl nezinu sevi vairs vajag cilvēki biju viss nekad jūsu
		varētu teica nebija pie tur vienkārši būtu vienmēr viņai šis labāk jūtos arī neko domāju
		nekā vari tagad mans izdarīt vairāk esam kāds vajadzētu mūsu tiešām gribu bez pats
		diezgan viņiem tam pa palīdzēt kurš esat varu visi viens nevar mājās jo šķiet mazliet
		runāt`),
	"et": strings.Fields(`on ma ei sa ta kas see et seda me kui oma olen mul oli ole mu ja mulle keelt väga ära
		mida minu pole oled mis nad miks kõik selle mind kus tahan te midagi siin sulle meeldib
		sul su sinu kes kuidas veel palju nii teie sind koer tema palun teha hea ema ütles räägi
		täna keegi ilus välja kunagi isa saa kaks keel meie talle eile maja mitte minna suur tea
		vaja homme tean seal prantsuse pean hästi tal pealinn tagasi mina taha olnud raha räägin
		selles koju või raamatu teda tahab nüüd arvan juba aru kass inglise tere minema auto
		meil ka aga üle tegema kell nagu kolm ainult rääkida oleme koos siis eest aega süüa`),
	"ms": strings.Fields(`saya tidak yang awak dia di itu ini akan untuk anda apa dengan ke kita dan telah boleh
		pergi kami dalam tahu ada kamu adalah orang adakah hari sedang perlu mereka mahu kepada
		pada lagi rumah sudah makan seorang tak bahasa dari lebih bukan sangat bahawa semua suka
		sini pernah kerana mana jangan mempunyai satu daripada perkara datang dapat beliau ia
		buku menjadi sama melakukannya rasa berkata nak tentang bercakap masa malam apakah
		bagaimana berada sekarang banyak mengapa ساي baik siapa memberitahu buat sebuah seperti
		aku kereta lama belajar tinggal ialah tahun anak sebelum pasti tiada bolehkah mungkin
		sahaja tetapi melakukan membuat masih berapa bersama mesti tidur atas berbuat kali jika
		dua kerja wang lelaki masalah oleh berjalan ibu tempat`),
	"tl": strings.Fields(`ang sa ng po na ko mga hindi si ako mo ni ba ito may siya niya ka ay ninyo akong gusto
		kung at nang iyon iyan isang para wala kong pong alam lang kayo kailangan ano pa akin
		lahat kami namin tayo siyang natin araw huwag kanyang mas walang sila nila gawin dapat
		bang bakit isa bahay mong kay niyo mag nasa maraming ngayon sino kaya nag tao puwede
		kayong mula pumunta iyo ayaw niyang saan dahil oras babae ninyong rin kang kanya bata
		nakita noong paano pag anong baka rito sinabi ilang dito loob pero mayroon pera kumain
		kahit kaming tingin taong kita itong tayong aking sasakyan kulay kaysa lalaki kayang
		trabaho buhay sabihin ginawa mahilig di puwedeng`),
	"is": strings.Fields(`að ég er í ekki á það hann þú við hún til og var þetta mér sem af fyrir með eru um þér
		en hvað mig fara honum því hefur þig eftir vera mjög svo gera ertu ert minn verður þau
		eins hef hans þegar út þessi frá hver okkar hafa hverju aftur vel get hvernig ef sér mun
		getur mikið okkur gær vinsamlegast kom dag allt ekkert tíma sé mín hana of tala upp
		svona aldrei þið fór hvar fer úr þarf henni segja koma læra ættir hvort þess mitt eða
		hversu klukkan hennar ráðlagði alltaf sá verið bara þinn vegna maður hér taka þessa
		enginn langar erum heim yfir undir voru veit áður dyrnar ár enn bók sinni`),
	"eu": strings.Fields(`da ez dut bat du egin zuen zen naiz nire dago nahi eta bere duzu hau hori egiten zer
		izan behar zure dira hitz ari esan zara nuen asko joan oso baino hemen ezin ni ditut al
		urte nintzen non dute uste gaur ikusi nik maite ditu ahal nago dugu zenbat zein ondo
		egon mesedez bizi gustatzen etorri ere utzi egingo nola dela inoiz eman izango zaude
		hiru bera egitea denbora gehiago liburu ona bi daude izena duela lan laylak baina batean
		gara beharko dituzu hil zu orain ezer polita zaitut nork beste erosi zuk buruz bakarrik
		hura zait nuke aita ezta ikasten zergatik jaten berak zuela ek duen on beti egun gure
		guztia zegoen egia oraindik zenuen daukat zion`),
	"la": strings.Fields(`est non in thomas et sunt mihi esse me sum ad quid hoc te ubi quam cum tibi ut hic es de
		se id eum didymus mea quod cur habet haec erat meus qui nihil valde sed eius quis ex a
		nunc quot thoman thōmās num ea ego si omnes estne thomae eam volo quae dixit linguam
		meum placet domum pater opus ei omnia potest e sumus semper librum habeo tua possum
		hodie nonne sit per nemo tu bene facere nos ab iam eo noli annos etiam ne nomen tuum
		illa lingua quo quaeso liber domus fuit video mater nobis homines vult natus canis meam
		scio ire nescio puer sine puto feles an loqui mei nōn deus venit tuus quando`),
	"eo": strings.Fields(`la mi estas li ne vi al en de ŝi ĉu ni por ke mia kaj tiu estis ĉi havas pli povas pri
		min tio kiel ili kun da ol kiu oni kiam tre via se lia per lin kion el vin sed je sian
		devas sur tiun plej dum volas tie sia pro mian ĝin ĝi ŝatas tion bone unu nur vian
		bonvolu scias ĉiam antaŭ ĉiuj esti post du nun hodiaŭ jam kio kiom bona tro tiel patro
		nia aŭ fari ĉe ankoraŭ diris kie ŝin neniam multe ĝis hieraŭ vidis tempo morgaŭ iri ŝia
		kiun parolas tute ĉiu sin ankaŭ homoj multaj ĉar domo estos faris havis iris ofte
		patrino sen ion granda libron neniu iom dek`),
	"af": strings.Fields(`nie ek is het die n jy my dit ons te om hy jou van vir in sy wat was sal gaan kan
		hierdie wil hulle moet baie met op haar doen en weet hoe as hom wees oor dat maak daar
		hou waar toe kom se werk praat aan na so word by sê iets hier u bly net nou eet
		asseblief laat sien een nog gee maar dink goed meer alles vergeet terug help gedoen
		altyd boek julle af nooit huis dis geld kinders wie daardie mense gesê hoekom nodig hê
		sou al twee mens soos deur wanneer voel mag niks lief tyd water vandag drink kar vriend
		ken of uit niemand kry begin glo neem groot beter`),
}

// neighbours are the languages DetectLanguage does not report. Without them their
// texts would pass for one of the others.
var neighbours = wordSet(`ca gl hr sl lt lv et ms tl is eu la eo af`)
